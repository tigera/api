// Copyright (c) 2024 Tigera, Inc. All rights reserved.

// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package v3

import (
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	KindBFDConfiguration     = "BFDConfiguration"
	KindBFDConfigurationList = "BFDConfigurationList"
)

// +genclient:nonNamespaced
// +kubebuilder:resource:scope=Cluster
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// BFDConfigurationList is a list of BFDConfiguration resources.
type BFDConfigurationList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty" protobuf:"bytes,1,opt,name=metadata"`
	Items           []BFDConfiguration `json:"items" protobuf:"bytes,2,rep,name=items"`
}

// +genclient
// +genclient:nonNamespaced
// +kubebuilder:resource:scope=Cluster
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

type BFDConfiguration struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata" protobuf:"bytes,1,opt,name=metadata"`
	Spec              BFDConfigurationSpec `json:"spec" protobuf:"bytes,2,opt,name=spec"`
}

// BFDConfigurationSpec contains the specification for a BFDConfiguration resource.
type BFDConfigurationSpec struct {
	// +kubebuilder:validation:MaxLength=1024
	NodeSelector string `json:"nodeSelector,omitempty" validate:"omitempty,selector"`

	// +listType=atomic
	Interfaces []BFDInterface `json:"interfaces,omitempty"`

	// Multihop holds the BFD parameters for sessions to BGP peers that are not directly
	// connected. These sessions come from BGPPeers with failureDetectionMode "BFD". When
	// Multihop is not set, they use the defaults of its fields.
	// +optional
	Multihop *BFDMultihop `json:"multihop,omitempty"`
}

// BFDInterface contains per-interface parameters for BFD failure detection.
type BFDInterface struct {
	// MatchPattern is a pattern to match one or more interfaces.
	// Supports exact interface names, match on interface prefixes (e.g., “eth*”),
	// or “*” to select all interfaces on the selected node(s).
	// +required
	MatchPattern string `json:"matchPattern,omitempty"`

	// MinimumRecvInterval is the minimum interval between received BFD packets. Must be a whole number of milliseconds greater than 0.
	// +optional
	// +kubebuilder:default="10ms"
	MinimumRecvInterval *metav1.Duration `json:"minimumRecvInterval,omitempty"`

	// MinimumSendInterval is the minimum interval between transmitted BFD packets. Must be a whole number of milliseconds greater than 0.
	// +optional
	// +kubebuilder:default="100ms"
	MinimumSendInterval *metav1.Duration `json:"minimumSendInterval,omitempty"`

	// IdleSendInterval is the interval between transmitted BFD packets when the BFD peer is idle. Must be a whole number of milliseconds greater than 0.
	// +optional
	// +kubebuilder:default="1m"
	IdleSendInterval *metav1.Duration `json:"idleSendInterval,omitempty"`

	// Multiplier is the number of intervals that must pass without receiving a BFD packet before the peer is considered down.
	// +optional
	// +kubebuilder:default=5
	Multiplier int `json:"multiplier,omitempty"`
}

// Defaults for the BFDMultihop fields. The default markers on those fields carry the same
// values, because a marker cannot refer to a constant.
const (
	DefaultBFDMultihopMinimumRecvInterval = 300 * time.Millisecond
	DefaultBFDMultihopMinimumSendInterval = 300 * time.Millisecond
	DefaultBFDMultihopIdleSendInterval    = time.Second
	DefaultBFDMultihopMultiplier          = 3
)

// BFDMultihop contains the parameters for multi-hop BFD sessions. Its defaults suit a
// routed path: they detect a failure in about a second.
type BFDMultihop struct {
	// MinimumRecvInterval is the minimum interval between received BFD packets.
	// Must be a whole number of milliseconds, from 1ms to 1h.
	// +optional
	// +kubebuilder:default="300ms"
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:MaxLength=32
	// +kubebuilder:validation:Pattern=`^([0-9]+(\.[0-9]+)?(ms|s|m|h))+$`
	// +kubebuilder:validation:XValidation:rule=`duration(self) >= duration("1ms") && duration(self) <= duration("1h")`,message="must be from 1ms to 1h"
	// +kubebuilder:validation:XValidation:rule=`int(duration(self)) % 1000000 == 0`,message="must be a whole number of milliseconds"
	MinimumRecvInterval *metav1.Duration `json:"minimumRecvInterval,omitempty"`

	// MinimumSendInterval is the minimum interval between transmitted BFD packets.
	// Must be a whole number of milliseconds, from 1ms to 1h.
	// +optional
	// +kubebuilder:default="300ms"
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:MaxLength=32
	// +kubebuilder:validation:Pattern=`^([0-9]+(\.[0-9]+)?(ms|s|m|h))+$`
	// +kubebuilder:validation:XValidation:rule=`duration(self) >= duration("1ms") && duration(self) <= duration("1h")`,message="must be from 1ms to 1h"
	// +kubebuilder:validation:XValidation:rule=`int(duration(self)) % 1000000 == 0`,message="must be a whole number of milliseconds"
	MinimumSendInterval *metav1.Duration `json:"minimumSendInterval,omitempty"`

	// IdleSendInterval is the interval between transmitted BFD packets while the session is down.
	// Must be a whole number of milliseconds, from 1ms to 1h.
	// +optional
	// +kubebuilder:default="1s"
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:MaxLength=32
	// +kubebuilder:validation:Pattern=`^([0-9]+(\.[0-9]+)?(ms|s|m|h))+$`
	// +kubebuilder:validation:XValidation:rule=`duration(self) >= duration("1ms") && duration(self) <= duration("1h")`,message="must be from 1ms to 1h"
	// +kubebuilder:validation:XValidation:rule=`int(duration(self)) % 1000000 == 0`,message="must be a whole number of milliseconds"
	IdleSendInterval *metav1.Duration `json:"idleSendInterval,omitempty"`

	// Multiplier is the number of intervals that must pass without receiving a BFD packet before the peer is considered down.
	// +optional
	// +kubebuilder:default=3
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=255
	Multiplier int `json:"multiplier,omitempty"`
}

// NewBFDConfiguration creates a new (zeroed) BFDConfiguration struct with the TypeMetadata initialised to the current
// version.
func NewBFDConfiguration() *BFDConfiguration {
	return &BFDConfiguration{
		TypeMeta: metav1.TypeMeta{
			Kind:       KindBFDConfiguration,
			APIVersion: GroupVersionCurrent,
		},
	}
}
