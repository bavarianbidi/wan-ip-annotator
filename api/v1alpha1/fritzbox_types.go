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

package v1alpha1

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// FritzBoxSpec defines the desired state of FritzBox!
type FritzBoxSpec struct {
	// ipaddress defines the network address of the fritzBox!
	// +kubebuilder:required
	IPAddress *string `json:"ipaddress"`

	// authentication defines the credentials used to authenticate against the fritzBox!
	// +kubebuilder:required
	Authentication Authentication `json:"authentication"`
}

type Authentication struct {
	// username is the user name to authenticate against the fritzBox!
	// +kubebuilder:required
	Username corev1.SecretKeySelector `json:"username"`

	// password is the password to authenticate against the fritzBox!
	// +kubebuilder:required
	Password corev1.SecretKeySelector `json:"password"`
}

// FritzBoxStatus defines the observed state of FritzBox.
type FritzBoxStatus struct {
	// conditions represent the current state of the FritzBox resource.
	// Each condition has a unique type and reflects the status of a specific aspect of the resource.
	//
	// Standard condition types include:
	// - "Available": the resource is fully functional
	// - "Progressing": the resource is being created or updated
	// - "Degraded": the resource failed to reach or maintain its desired state
	//
	// The status of each condition is one of True, False, or Unknown.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// externalIPv4 is the external assigned IPv4 address where the fritzBox! is reachable from the internet.
	ExternalIPv4 string `json:"externalIPv4,omitempty"`
	// externalIPv6 is the external assigned IPv6 address where the fritzBox! is reachable from the internet.
	ExternalIPv6 string `json:"externalIPv6,omitempty"`
	// internalIPv4 is the internal IP address of the fritzBox!
	InternalIPv4 string `json:"internalIPv4,omitempty"`
	// myFritzDNSName gives the FQDN of the external IPv4 if myFritz is enabled.
	MyFritzDNSName string `json:"myFritzDNSName,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// FritzBox is the Schema for the fritzboxes API
type FritzBox struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of FritzBox
	// +required
	Spec FritzBoxSpec `json:"spec"`

	// status defines the observed state of FritzBox
	// +optional
	Status FritzBoxStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// FritzBoxList contains a list of FritzBox
type FritzBoxList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []FritzBox `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &FritzBox{}, &FritzBoxList{})
		return nil
	})
}
