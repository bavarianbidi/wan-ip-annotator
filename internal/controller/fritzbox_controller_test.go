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

	"github.com/nitram509/gofritz/pkg/tr064model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.uber.org/mock/gomock"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	routerv1alpha1 "github.com/bavarianbidi/wan-ip-annotator/api/v1alpha1"
	"github.com/bavarianbidi/wan-ip-annotator/internal/client/fritz"
	fritzmock "github.com/bavarianbidi/wan-ip-annotator/internal/client/fritz/mock"
)

var _ = Describe("FritzBox Controller", func() {
	Context("When reconciling a resource", func() {
		const (
			resourceName      = "test-resource"
			resourceNamespace = "default"
		)

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: resourceNamespace,
		}
		fritzbox := &routerv1alpha1.FritzBox{}

		BeforeEach(func() {
			By("creating the custom resource for the Kind FritzBox")
			err := k8sClient.Get(ctx, typeNamespacedName, fritzbox)
			if err != nil && errors.IsNotFound(err) {
				resource := &routerv1alpha1.FritzBox{
					Name:      resourceName,
					Namespace: resourceNamespace,
					Spec: routerv1alpha1.FritzBoxSpec{
						IPAddress: "192.168.178.1",
						Authentication: routerv1alpha1.Authentication{
							Username: v1.SecretKeySelector{
								Name: "fritzbox-credential",
								Key:  "username",
							},
							Password: v1.SecretKeySelector{
								Name: "fritzbox-credential",
								Key:  "password",
							},
						},
					},
				}
				Expect(k8sClient.Create(ctx, resource)).To(Succeed())
			}
		})

		AfterEach(func() {
			// TODO(user): Cleanup logic after each test, like removing the resource instance.
			resource := &routerv1alpha1.FritzBox{}
			err := k8sClient.Get(ctx, typeNamespacedName, resource)
			Expect(err).NotTo(HaveOccurred())

			By("Cleanup the specific resource instance FritzBox")
			Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
		})
		It("should successfully reconcile the resource", func() {
			By("creating the credentials Secret")
			secret := &v1.Secret{
				Name:      "fritzbox-credential",
				Namespace: resourceNamespace,
				Data: map[string][]byte{
					"username": []byte("test-user"),
					"password": []byte("test-password"),
				},
			}
			Expect(k8sClient.Create(ctx, secret)).To(Succeed())
			DeferCleanup(func() {
				Expect(k8sClient.Delete(ctx, secret)).To(Succeed())
			})

			mockController := gomock.NewController(GinkgoT())
			mockClient := fritzmock.NewMockFritzGatewayClient(mockController)
			response := tr064model.GetAppRemoteInfoResponse{
				ExternalIPAddress:   "203.0.113.1",
				ExternalIPv6Address: "2001:db8::1",
				IPAddress:           "192.168.178.1",
				MyFritzDynDNSName:   "example.myfritz.net",
			}
			mockClient.EXPECT().GetAppRemoteInfo().Return(response, nil).Times(1)

			By("Reconciling the created resource")
			controllerReconciler := &FritzBoxReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
				newFritzGatewayClient: func(host, username, password string) fritz.FritzGatewayClient {
					Expect(host).To(Equal("192.168.178.1"))
					Expect(username).To(Equal("test-user"))
					Expect(password).To(Equal("test-password"))
					return mockClient
				},
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("checking the persisted FritzBox status")
			updated := &routerv1alpha1.FritzBox{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, updated)).To(Succeed())
			Expect(updated.Status.ExternalIPv4).To(Equal(response.ExternalIPAddress))
			Expect(updated.Status.ExternalIPv6).To(Equal(response.ExternalIPv6Address))
			Expect(updated.Status.InternalIPv4).To(Equal(response.IPAddress))
			Expect(updated.Status.MyFritzDNSName).To(Equal(response.MyFritzDynDNSName))
		})
		It("should fail the reconcile the resource as secret is missing", func() {
			By("Reconciling the created resource")
			controllerReconciler := &FritzBoxReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(HavePrefix("failed to read username from Secret"))
		})
	})
})
