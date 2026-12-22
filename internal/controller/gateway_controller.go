/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"

	routerv1alpha1 "github.com/bavarianbidi/wan-ip-annotator/api/v1alpha1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/selection"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
	gatewaynetworkingk8siov1 "sigs.k8s.io/gateway-api/apis/v1"
	gatewaynetworkingk8siov1applyconfiguration "sigs.k8s.io/gateway-api/applyconfiguration/apis/v1"
)

// GatewayReconciler reconciles a Gateway object
type GatewayReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=gateway.networking.k8s.io.wan-ip-annotator.io,resources=gateways,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=gateway.networking.k8s.io.wan-ip-annotator.io,resources=gateways/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=gateway.networking.k8s.io.wan-ip-annotator.io,resources=gateways/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the Gateway object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.25.0/pkg/reconcile
func (r *GatewayReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {

	log := logf.FromContext(ctx)

	gateway := &gatewaynetworkingk8siov1.Gateway{}
	if err := r.Get(ctx, req.NamespacedName, gateway); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		log.Error(err, "cannot fetch Pool")
		return ctrl.Result{}, err
	}

	// future plan
	// add a wan-ip-annotator condition

	log.Info("reconciling gateway")

	// with the gateway at hand we need to get the reference to the external router
	// to get the IP address
	var routerNamespacedName types.NamespacedName

	gatewayLabels := gateway.GetLabels()
	for k, v := range gatewayLabels {
		log.Info("label and values", "key", k, "value", v)
		if k == routerNameLabel {
			routerNamespacedName.Name = v
		}

		// if k == routerNameSpaceLabel {
		// routerNamespacedName.Namespace = v
		routerNamespacedName.Namespace = "default"
		// }
	}

	router := &routerv1alpha1.FritzBox{}
	if err := r.Get(ctx, routerNamespacedName, router); err != nil {
		if apierrors.IsNotFound(err) {
			log.Error(err, "router does not exist")
			return ctrl.Result{}, nil
		}
		log.Error(err, "cannot fetch Pool")
		return ctrl.Result{}, err
	}

	if gateway.Annotations[targetAnnotation] == router.Status.ExternalIPv4 {
		log.Info("current IP still valid - no need to update Gateway target")
		return ctrl.Result{}, nil
	}

	gwApplyConfig := gatewaynetworkingk8siov1applyconfiguration.Gateway(gateway.Name, gateway.Namespace).
		WithAnnotations(map[string]string{targetAnnotation: router.Status.ExternalIPv4})
	if err := r.Apply(ctx, gwApplyConfig, client.FieldOwner(fieldOwner), client.ForceOwnership); err != nil {
		return ctrl.Result{}, err
	}
	log.Info("Updated Gateway target", "namespace", gateway.Namespace, "name", gateway.Name, "target", router.Status.ExternalIPv4)

	return ctrl.Result{}, nil
}

// RouterNameSelector selects objects that have the router-name label set.
func RouterNameSelector() (labels.Selector, error) {
	requirement, err := labels.NewRequirement(routerNameLabel, selection.Exists, nil)
	if err != nil {
		return nil, err
	}
	return labels.NewSelector().Add(*requirement), nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *GatewayReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&gatewaynetworkingk8siov1.Gateway{}).
		Watches(
			// watch for all router objects
			&routerv1alpha1.FritzBox{},
			// check if we have a gateway for the updated router event
			handler.EnqueueRequestsFromMapFunc(r.gatewaysForFritzBox),
			// and check if the status of a router has changed
			builder.WithPredicates(predicate.Funcs{
				CreateFunc: func(event.CreateEvent) bool { return false },
				DeleteFunc: func(event.DeleteEvent) bool { return false },
				UpdateFunc: func(e event.UpdateEvent) bool {
					oldFritzBox, okOld := e.ObjectOld.(*routerv1alpha1.FritzBox)
					newFritzBox, okNew := e.ObjectNew.(*routerv1alpha1.FritzBox)
					if !okOld || !okNew {
						return false
					}
					return !equality.Semantic.DeepEqual(oldFritzBox.Status, newFritzBox.Status)
				},
			}),
		).
		Named("gateway").
		Complete(r)
}

// check if an updated FritzBox is used in one of the Gateways
func (r *GatewayReconciler) gatewaysForFritzBox(ctx context.Context, obj client.Object) []reconcile.Request {
	log := logf.FromContext(ctx)

	gateways := &gatewaynetworkingk8siov1.GatewayList{}
	if err := r.List(ctx, gateways, client.MatchingLabels{
		routerTypeLabel: routerTypeFritzBox,
		routerNameLabel: obj.GetName(),
	}); err != nil {
		log.Error(err, "Failed to list Gateways for FritzBox")
		return nil
	}

	var requests []reconcile.Request
	for _, gateway := range gateways.Items {
		requests = append(requests, reconcile.Request{
			Namespace: gateway.Namespace, Name: gateway.Name,
		})
	}

	return requests
}
