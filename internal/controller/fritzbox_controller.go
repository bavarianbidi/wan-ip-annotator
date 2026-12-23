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
	"fmt"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	gatewayv1 "sigs.k8s.io/gateway-api/apis/v1"

	routerv1alpha1 "github.com/bavarianbidi/wan-ip-annotator/api/v1alpha1"
	"github.com/bavarianbidi/wan-ip-annotator/internal/client/fritz"
	"github.com/bavarianbidi/wan-ip-annotator/internal/key"
)

// FritzBoxReconciler reconciles a FritzBox object
type FritzBoxReconciler struct {
	client.Client
	Scheme                *runtime.Scheme
	newFritzGatewayClient func(host, username, password string) fritz.FritzGatewayClient
}

// +kubebuilder:rbac:groups=router.wan-ip-annotator.io,resources=fritzboxes,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=router.wan-ip-annotator.io,resources=fritzboxes/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=router.wan-ip-annotator.io,resources=fritzboxes/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the FritzBox object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.25.0/pkg/reconcile
func (r *FritzBoxReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	fritzBox := &routerv1alpha1.FritzBox{}
	if err := r.Get(ctx, req.NamespacedName, fritzBox); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		log.Error(err, "cannot fetch Pool")
		return ctrl.Result{}, err
	}

	log.Info("reconciling fritz box", "address", fritzBox.Spec.IPAddress)

	username, err := r.secretValue(ctx, fritzBox.Namespace, fritzBox.Spec.Authentication.Username)
	if err != nil {
		err = fmt.Errorf("failed to read username from Secret: %w", err)
		log.Error(err, "Failed to read username from Secret")
		return ctrl.Result{}, err
	}

	password, err := r.secretValue(ctx, fritzBox.Namespace, fritzBox.Spec.Authentication.Password)
	if err != nil {
		err = fmt.Errorf("failed to read password from Secret: %w", err)
		log.Error(err, "Failed to read password from Secret")
		return ctrl.Result{}, err
	}

	host := fritzBox.Spec.IPAddress

	log.Info("try to get WAN addresses")

	fbClient := r.fritzClient(host, username, password)
	fbInfo, err := fbClient.GetAppRemoteInfo()
	if err != nil {
		log.Error(err, "failed to get remote info from FritzBox")
		return ctrl.Result{}, err

	}

	log.Info("Fetched FritzBox information", "external ipv4", fbInfo.ExternalIPAddress, "external ipv6", fbInfo.ExternalIPv6Address, "internal ipv4", fbInfo.IPAddress, "my fritz DynDNS Name", fbInfo.MyFritzDynDNSName)

	fritzBox.Status.ExternalIPv4 = fbInfo.ExternalIPAddress
	fritzBox.Status.ExternalIPv6 = fbInfo.ExternalIPv6Address
	fritzBox.Status.InternalIPv4 = fbInfo.IPAddress
	fritzBox.Status.MyFritzDNSName = fbInfo.MyFritzDynDNSName

	if err := r.Status().Update(ctx, fritzBox); err != nil {
		log.Error(err, "Failed to update status")
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

func (r *FritzBoxReconciler) fritzClient(host, username, password string) fritz.FritzGatewayClient {
	if r.newFritzGatewayClient != nil {
		return r.newFritzGatewayClient(host, username, password)
	}
	return fritz.NewFritzGatewayClient(host, username, password)
}

func (r *FritzBoxReconciler) secretValue(ctx context.Context, namespace string, selector corev1.SecretKeySelector) (string, error) {
	secret := &corev1.Secret{}
	if err := r.Get(ctx, types.NamespacedName{Namespace: namespace, Name: selector.Name}, secret); err != nil {
		return "", err
	}

	value, ok := secret.Data[selector.Key]
	if !ok {
		return "", fmt.Errorf("key %q not found in secret %q", selector.Key, selector.Name)
	}

	return string(value), nil
}

func (r *FritzBoxReconciler) fritzBoxForGateway(ctx context.Context, obj client.Object) []reconcile.Request {
	log := logf.FromContext(ctx)

	fritzBoxes := &routerv1alpha1.FritzBoxList{}
	if err := r.List(ctx, fritzBoxes); err != nil {
		log.Error(err, "Failed to list FritzBoxes for Gateway")
		return nil
	}

	var requests []reconcile.Request
	for _, fritzBox := range fritzBoxes.Items {
		if fritzBox.Name == obj.GetLabels()[key.RouterNameLabel] {
			requests = append(requests, reconcile.Request{
				Namespace: fritzBox.Namespace, Name: fritzBox.Name,
			})
		}
	}

	return requests
}

// SetupWithManager sets up the controller with the Manager.
func (r *FritzBoxReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&routerv1alpha1.FritzBox{}).
		Named("fritzbox").
		Watches(
			&gatewayv1.Gateway{},
			handler.EnqueueRequestsFromMapFunc(r.fritzBoxForGateway),
			builder.WithPredicates(predicate.NewPredicateFuncs(func(obj client.Object) bool {
				return obj.GetLabels()[key.RouterTypeLabel] == key.RouterTypeFritzBox
			})),
		).
		Complete(r)
}
