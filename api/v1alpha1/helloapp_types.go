// +kubebuilder:object:generate=true
// +groupName=demo.example.com
package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// HelloAppSpec defines the desired state of HelloApp (what the user asks for).
type HelloAppSpec struct {
	// Message is the greeting text to render.
	// +kubebuilder:validation:MinLength=1
	Message string `json:"message"`

	// Count is how many times to repeat or scale the greeting.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=10
	// +kubebuilder:default=1
	// +optional
	Count int32 `json:"count,omitempty"`
}

// HelloAppStatus defines the observed state of HelloApp (what the controller reports back).
type HelloAppStatus struct {
	// RenderedGreeting is the final computed message produced by the controller.
	RenderedGreeting string `json:"renderedGreeting,omitempty"`

	// ConfigMapName is the name of the child ConfigMap managed by this HelloApp.
	ConfigMapName string `json:"configMapName,omitempty"`

	// AvailableReplicas is the number of ready HTTP Pods serving the greeting.
	AvailableReplicas int32 `json:"availableReplicas"`

	// ServiceURL is the in-cluster HTTP URL serving the greeting page.
	ServiceURL string `json:"serviceURL,omitempty"`

	// Ready indicates whether all desired HTTP Pods are available and serving traffic.
	Ready bool `json:"ready,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Message",type="string",JSONPath=".spec.message"
// +kubebuilder:printcolumn:name="Desired",type="integer",JSONPath=".spec.count"
// +kubebuilder:printcolumn:name="Available",type="integer",JSONPath=".status.availableReplicas"
// +kubebuilder:printcolumn:name="URL",type="string",JSONPath=".status.serviceURL"
// +kubebuilder:printcolumn:name="Ready",type="boolean",JSONPath=".status.ready"

// HelloApp is the Schema for the helloapps API.
type HelloApp struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   HelloAppSpec   `json:"spec,omitempty"`
	Status HelloAppStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// HelloAppList contains a list of HelloApp objects (used when running `kubectl get helloapps`).
type HelloAppList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []HelloApp `json:"items"`
}
