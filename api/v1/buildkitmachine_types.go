/*
Copyright 2025.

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

package v1

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// BuildkitMachineVariant describes the security posture that should be used when
// running BuildKit. The variant determines the pod security context and
// associated configuration that will be rendered for the controller generated
// manifests.
type BuildkitMachineVariant string

const (
	// BuildkitMachineVariantPrivileged instructs the controller to launch the
	// BuildKit pod as the fully privileged root user. This variant mirrors the
	// behaviour of manifests suffixed with `.privileged.yaml`.
	BuildkitMachineVariantPrivileged BuildkitMachineVariant = "privileged"
	// BuildkitMachineVariantRootless instructs the controller to launch the
	// BuildKit pod as a non-root user (UID 1000). This variant mirrors the
	// behaviour of manifests suffixed with `.rootless.yaml`.
	BuildkitMachineVariantRootless BuildkitMachineVariant = "rootless"
	// BuildkitMachineVariantUserNS instructs the controller to launch the
	// BuildKit pod with Kubernetes user namespaces enabled. This variant
	// mirrors the behaviour of manifests suffixed with `.userns.yaml`.
	BuildkitMachineVariantUserNS BuildkitMachineVariant = "userns"
)

// ResourceSpec captures pod level resource requirements and volume configuration
// for a BuildKit deployment.
type ResourceSpec struct {
	// requests are the desired minimum compute resources for the BuildKit pod.
	// +optional
	Requests corev1.ResourceList `json:"requests,omitempty"`
	// limits are the hard caps for compute resources the BuildKit pod can
	// consume.
	// +optional
	Limits corev1.ResourceList `json:"limits,omitempty"`
	// volume describes the persistent storage that should be provisioned for the
	// BuildKit pod.
	// +optional
	Volume *VolumeSpec `json:"volume,omitempty"`
}

// VolumeSpec defines the desired characteristics of the persistent volume that
// backs the BuildKit pod's root filesystem or cache.
type VolumeSpec struct {
	// size is the requested storage capacity for the volume (e.g. "20Gi").
	Size string `json:"size"`
	// storageClassName is the Kubernetes StorageClass that should be used when
	// provisioning the persistent volume claim.
	// +optional
	StorageClassName *string `json:"storageClassName,omitempty"`
	// accessModes define the Kubernetes access modes for the persistent volume
	// claim.
	// +optional
	AccessModes []corev1.PersistentVolumeAccessMode `json:"accessModes,omitempty"`
	// volumeMode specifies whether the volume should be mounted as a filesystem
	// or block device.
	// +optional
	VolumeMode *corev1.PersistentVolumeMode `json:"volumeMode,omitempty"`
	// selector can be used to bind the claim to a specific persistent volume
	// that matches the provided label selector.
	// +optional
	Selector *metav1.LabelSelector `json:"selector,omitempty"`
	// annotations are applied to the generated PersistentVolumeClaim resource.
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`
}

// BuildkitMachineSpec defines the desired state of BuildkitMachine.
type BuildkitMachineSpec struct {
	// secret references the secret containing registry credentials used by the
	// BuildKit instance.
	// +optional
	Secret *string `json:"secret,omitempty"`
	// variant selects the security profile for the BuildKit deployment. If not
	// specified the controller defaults to the privileged variant.
	// +optional
	// +kubebuilder:validation:Enum=privileged;rootless;userns
	Variant BuildkitMachineVariant `json:"variant,omitempty"`
	// resources describe compute and storage requirements for the BuildKit pod.
	// +optional
	Resources *ResourceSpec `json:"resources,omitempty"`
	// nodeSelector constrains which nodes are eligible to run the BuildKit pod.
	// +optional
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`
	// tolerations are applied to the BuildKit pod, allowing it to schedule onto
	// nodes with matching taints.
	// +optional
	Tolerations []corev1.Toleration `json:"tolerations,omitempty"`
	// foo is an example field of BuildkitMachine. Edit buildkitmachine_types.go
	// to remove/update.
	// +optional
	Foo *string `json:"foo,omitempty"`
}

// BuildkitMachineStatus defines the observed state of BuildkitMachine.
type BuildkitMachineStatus struct {
	// conditions represent the current state of the BuildkitMachine resource.
	// Each condition has a unique type and reflects the status of a specific
	// aspect of the resource.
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
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// BuildkitMachine is the Schema for the buildkitmachines API.
type BuildkitMachine struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty,omitzero"`

	// spec defines the desired state of BuildkitMachine.
	// +required
	Spec BuildkitMachineSpec `json:"spec"`

	// status defines the observed state of BuildkitMachine.
	// +optional
	Status BuildkitMachineStatus `json:"status,omitempty,omitzero"`
}

// +kubebuilder:object:root=true

// BuildkitMachineList contains a list of BuildkitMachine resources.
type BuildkitMachineList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []BuildkitMachine `json:"items"`
}

func init() {
	SchemeBuilder.Register(&BuildkitMachine{}, &BuildkitMachineList{})
}
