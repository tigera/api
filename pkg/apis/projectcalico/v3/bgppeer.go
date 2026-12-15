// Copyright (c) 2017,2020-2021,2026 Tigera, Inc. All rights reserved.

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
	"github.com/tigera/api/pkg/lib/numorstring"
	k8sv1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	KindBGPPeer     = "BGPPeer"
	KindBGPPeerList = "BGPPeerList"
)

// +genclient:nonNamespaced
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// BGPPeerList is a list of BGPPeer resources.
type BGPPeerList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty" protobuf:"bytes,1,opt,name=metadata"`
	Items           []BGPPeer `json:"items" protobuf:"bytes,2,rep,name=items"`
}

// +genclient
// +genclient:nonNamespaced
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:printcolumn:name="Node Selector",type="string",JSONPath=".spec.nodeSelector",description="Selector for the nodes that should have this peering"
// +kubebuilder:printcolumn:name="Node",type="string",JSONPath=".spec.node",description="The node name identifying the Calico node instance that is targeted by this peer"
// +kubebuilder:printcolumn:name="Local ASN",type="string",JSONPath=".spec.localASNumber",description="The optional Local AS Number to use when peering with this remote peer"
// +kubebuilder:printcolumn:name="Peer Selector",type="string",JSONPath=".spec.peerSelector",description="Selector for the remote nodes to peer with"
// +kubebuilder:printcolumn:name="Peer IP",type="string",JSONPath=".spec.peerIP",description="The IP address of the peer followed by an optional port number to peer with"
// +kubebuilder:printcolumn:name="Peer ASN",type="string",JSONPath=".spec.asNumber",description="The AS Number of the peer"

type BGPPeer struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata" protobuf:"bytes,1,opt,name=metadata"`

	Spec BGPPeerSpec `json:"spec" protobuf:"bytes,2,opt,name=spec"`
}

// BGPPeerSpec contains the specification for a BGPPeer resource.
// +kubebuilder:validation:XValidation:rule="(!has(self.node) || size(self.node) == 0) || (!has(self.nodeSelector) || size(self.nodeSelector) == 0)",message="node and nodeSelector cannot both be set",reason=FieldValueForbidden
// +kubebuilder:validation:XValidation:rule="(!has(self.peerIP) || size(self.peerIP) == 0) || (!has(self.peerSelector) || size(self.peerSelector) == 0)",message="peerIP and peerSelector cannot both be set",reason=FieldValueForbidden
// +kubebuilder:validation:XValidation:rule="(!has(self.peerSelector) || size(self.peerSelector) == 0) || !has(self.asNumber) || self.asNumber == 0",message="asNumber must be empty when peerSelector is set",reason=FieldValueForbidden
// +kubebuilder:validation:XValidation:rule="(!has(self.localWorkloadSelector) || size(self.localWorkloadSelector) == 0) || (!has(self.peerIP) || size(self.peerIP) == 0)",message="peerIP must be empty when localWorkloadSelector is set",reason=FieldValueForbidden
// +kubebuilder:validation:XValidation:rule="(!has(self.localWorkloadSelector) || size(self.localWorkloadSelector) == 0) || (!has(self.peerSelector) || size(self.peerSelector) == 0)",message="peerSelector must be empty when localWorkloadSelector is set",reason=FieldValueForbidden
// +kubebuilder:validation:XValidation:rule="(!has(self.localWorkloadSelector) || size(self.localWorkloadSelector) == 0) || (has(self.asNumber) && self.asNumber != 0)",message="asNumber is required when localWorkloadSelector is set",reason=FieldValueInvalid
// +kubebuilder:validation:XValidation:rule="!has(self.reachableBy) || size(self.reachableBy) == 0 || (has(self.peerIP) && size(self.peerIP) > 0)",message="reachableBy must be empty when peerIP is empty",reason=FieldValueForbidden
// +kubebuilder:validation:XValidation:rule="!has(self.keepOriginalNextHop) || !self.keepOriginalNextHop || !has(self.nextHopMode)",message="keepOriginalNextHop and nextHopMode cannot both be set; keepOriginalNextHop is deprecated, use nextHopMode instead",reason=FieldValueForbidden
// +kubebuilder:validation:XValidation:rule="(!has(self.network) || size(self.network) == 0) || (!has(self.externalNetwork) || size(self.externalNetwork) == 0)",message="network and externalNetwork cannot both be set",reason=FieldValueForbidden
// +kubebuilder:validation:XValidation:rule="(!has(self.peerSelector) || size(self.peerSelector) == 0) || (!has(self.connectionMode) || self.connectionMode == 'Auto')",message="connectionMode must be Auto when peerSelector is set",reason=FieldValueForbidden
// +kubebuilder:validation:XValidation:rule="!has(self.bfd) || (has(self.failureDetectionMode) && self.failureDetectionMode in ['BFD', 'BFDIfDirectlyConnected'])",message="bfd requires failureDetectionMode BFD or BFDIfDirectlyConnected",reason=FieldValueForbidden
type BGPPeerSpec struct {
	// The node name identifying the Calico node instance that is targeted by this peer.
	// If this is not set, and no nodeSelector is specified, then this BGP peer selects all
	// nodes in the cluster.
	// +optional
	// +kubebuilder:validation:MaxLength=253
	Node string `json:"node,omitempty" validate:"omitempty,name"`

	// Selector for the nodes that should have this peering.  When this is set, the Node
	// field must be empty.
	// +optional
	// +kubebuilder:validation:MaxLength=1024
	NodeSelector string `json:"nodeSelector,omitempty" validate:"omitempty,selector"`

	// The IP address of the peer followed by an optional port number to peer with.
	// If port number is given, format should be `[<IPv6>]:port` or `<IPv4>:<port>` for IPv4.
	// If optional port number is not set, and this peer IP and ASNumber belongs to a calico/node
	// with ListenPort set in BGPConfiguration, then we use that port to peer.
	// +optional
	// +kubebuilder:validation:MaxLength=64
	// +kubebuilder:validation:XValidation:rule="self == '' || isIP(self) || (self.startsWith('[') && self.matches('[]]:[0-9]{1,5}$') && isIP(self.substring(1, self.lastIndexOf(']:'))) && int(self.substring(self.lastIndexOf(']:') + 2)) >= 1 && int(self.substring(self.lastIndexOf(']:') + 2)) <= 65535) || (self.matches('^[0-9.]+:[0-9]{1,5}$') && isIP(self.substring(0, self.lastIndexOf(':'))) && int(self.substring(self.lastIndexOf(':') + 1)) >= 1 && int(self.substring(self.lastIndexOf(':') + 1)) <= 65535)",message="peerIP must be an IP address, optionally with a port as <IPv4>:<port> or [<IPv6>]:<port>",reason=FieldValueInvalid
	PeerIP string `json:"peerIP,omitempty" validate:"omitempty,IP:port"`

	// The AS Number of the peer.
	// +optional
	ASNumber numorstring.ASNumber `json:"asNumber,omitempty"`

	// The optional Local AS Number to use when peering with this remote peer.
	// If not specified, the AS Number defined in default BGPConfiguration will be used.
	// +optional
	LocalASNumber *numorstring.ASNumber `json:"localASNumber,omitempty"`

	// Extensions is a mapping of keys to values that can be used in custom BGP templates
	// +optional
	Extensions map[string]string `json:"extensions,omitempty" validate:"omitempty"`

	// Selector for the remote nodes to peer with.  When this is set, the PeerIP and
	// ASNumber fields must be empty.  For each peering between the local node and
	// selected remote nodes, we configure an IPv4 peering if both ends have
	// NodeBGPSpec.IPv4Address specified, and an IPv6 peering if both ends have
	// NodeBGPSpec.IPv6Address specified.  The remote AS number comes from the remote
	// node's NodeBGPSpec.ASNumber, or the global default if that is not set.
	// +optional
	// +kubebuilder:validation:MaxLength=1024
	PeerSelector string `json:"peerSelector,omitempty" validate:"omitempty,selector"`

	// Option to keep the original nexthop field when routes are sent to a BGP Peer.
	// Setting "true" configures the selected BGP Peers node to use the "next hop keep;"
	// instead of "next hop self;"(default) in the specific branch of the Node on "bird.cfg".
	// Note: that this field is deprecated. Users should use the NextHopMode field to control
	// the next hop attribute for a BGP peer.
	KeepOriginalNextHop bool `json:"keepOriginalNextHop,omitempty"`

	// NextHopMode defines the method of calculating the next hop attribute for received routes.
	// This replaces and expands the deprecated KeepOriginalNextHop field.
	// Users should use this setting to control the next hop attribute for a BGP peer.
	// When this is set, the value of the KeepOriginalNextHop field is ignored.
	// if neither keepOriginalNextHop or nextHopMode is specified, BGP's default behaviour is used.
	// Set it to “Auto” to apply BGP’s default behaviour.
	// Set it to "Self" to configure "next hop self;" in "bird.cfg".
	// Set it to "Keep" to configure "next hop keep;" in "bird.cfg".
	// +optional
	NextHopMode *NextHopMode `json:"nextHopMode,omitempty"`

	// Optional BGP password for the peerings generated by this BGPPeer resource.
	Password *BGPPassword `json:"password,omitempty" validate:"omitempty"`

	// Specifies whether and how to configure a source address for the peerings generated by
	// this BGPPeer resource.  Default value "UseNodeIP" means to configure the node IP as the
	// source address.  "None" means not to configure a source address.
	SourceAddress SourceAddress `json:"sourceAddress,omitempty"`

	// Specifies whether and how to detect loss of connectivity on the peerings generated by
	// this BGPPeer resource.  Default value "None" means nothing beyond BGP's own (slow) hold
	// timer.  "BFDIfDirectlyConnected" means to use BFD when the peer is directly connected.
	// "BFD" means to use BFD on every peering, including multi-hop peerings to peers that are
	// not directly connected.  A multi-hop peering gets BFD only when it has a source address,
	// so not when SourceAddress is "None".
	FailureDetectionMode FailureDetectionMode `json:"failureDetectionMode,omitempty"`

	// BFD holds the BFD settings for the peerings generated by this BGPPeer resource.  It
	// requires FailureDetectionMode "BFD" or "BFDIfDirectlyConnected".
	// +optional
	BFD *BGPPeerBFD `json:"bfd,omitempty"`

	// Specifies restart behaviour to configure on the peerings generated by this BGPPeer
	// resource.  Default value "GracefulRestart" means traditional graceful restart.
	// "LongLivedGracefulRestart" means LLGR according to draft-uttaro-idr-bgp-persistence-05.
	RestartMode RestartMode `json:"restartMode,omitempty"`

	// Time to allow for software restart.  When specified, this is configured as the graceful
	// restart timeout when RestartMode is "GracefulRestart", and as the LLGR stale time when
	// RestartMode is "LongLivedGracefulRestart".  When not specified, the BIRD defaults are
	// used, which are 120s for "GracefulRestart" and 3600s for "LongLivedGracefulRestart".
	MaxRestartTime *metav1.Duration `json:"maxRestartTime,omitempty"`

	// Specifies the BIRD "gateway" mode, i.e. method for computing the immediate next hop for
	// each received route, for peerings generated by this BGPPeer resource.  Default value
	// "Recursive" means "gateway recursive".  "DirectIfDirectlyConnected" means to configure
	// "gateway direct" when the peer is directly connected.
	BIRDGatewayMode BIRDGatewayMode `json:"birdGatewayMode,omitempty"`

	// KeepaliveTime specifies the delay in seconds between sending consecutive Keepalive messages.
	// When specified, this configures the BGP keepalive timer for the peerings generated by this BGPPeer resource.
	// If not specified, BIRD uses its default keepalive time (one third of the hold time).
	KeepaliveTime *metav1.Duration `json:"keepaliveTime,omitempty"`

	// Maximum number of local AS numbers that are allowed in the AS path for received routes.
	// This removes BGP loop prevention and should only be used if absolutely necessary.
	// +optional
	NumAllowedLocalASNumbers *int32 `json:"numAllowedLocalASNumbers,omitempty"`

	// TTLSecurity enables the generalized TTL security mechanism (GTSM) which protects against spoofed packets by
	// ignoring received packets with a smaller than expected TTL value. The provided value is the number of hops
	// (edges) between the peers.
	// +optional
	TTLSecurity *uint8 `json:"ttlSecurity,omitempty"`

	// The ordered set of BGPFilters applied on this BGP peer.
	// +optional
	// +listType=atomic
	Filters []string `json:"filters,omitempty" validate:"omitempty,dive,name"`

	// Name of the external network to which this peer belongs.  Cannot be set if network is set.
	// +optional
	// +kubebuilder:validation:MaxLength=253
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$`
	ExternalNetwork string `json:"externalNetwork,omitempty" validate:"omitempty,name"`

	// Name of the network to which this peer belongs.  Cannot be set if externalNetwork is set.
	// +optional
	// +kubebuilder:validation:MaxLength=253
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$`
	Network string `json:"network,omitempty" validate:"omitempty,name"`

	// Add an exact, i.e. /32, static route toward peer IP in order to prevent route flapping.
	// ReachableBy contains the address of the gateway which peer can be reached by.
	// +optional
	// +kubebuilder:validation:MaxLength=64
	ReachableBy string `json:"reachableBy,omitempty" validate:"omitempty,reachableBy"`

	// Selector for the local workload that the node should peer with. When this is set, the peerSelector and peerIP fields must be empty,
	// and the ASNumber must not be empty.
	// +optional
	// +kubebuilder:validation:MaxLength=1024
	LocalWorkloadSelector string `json:"localWorkloadSelector,omitempty" validate:"omitempty,selector"`

	// ReversePeering, for peerings between Calico nodes controls whether
	// the reverse peering from nodes selected by peerSelector is generated
	// automatically. If set to Manual, a separate BGPPeer must be created
	// for the reverse peering. [Default: Auto]
	// +kubebuilder:validation:Enum=Auto;Manual;
	ReversePeering *ReversePeering `json:"reversePeering,omitempty"`

	// ConnectionMode controls which end initiates the BGP TCP connection for the peerings generated
	// by this resource, from the perspective of the node(s) selected by Node/NodeSelector. "Auto"
	// (the default, equivalent to leaving the field unset) uses Calico's built-in active/passive
	// selection. "Active" makes the selected node(s) initiate the connection; "Passive" makes them
	// wait for the far end to initiate. Active and Passive are only valid for an explicit-PeerIP or
	// LocalWorkloadSelector peer; a PeerSelector peer must be Auto (Calico owns both ends). When
	// PeerIP matches another cluster node, the automatically-generated reverse peering takes the
	// opposite mode.
	// [Default: Auto]
	// +kubebuilder:default=Auto
	// +kubebuilder:validation:Enum=Auto;Active;Passive
	ConnectionMode BGPPeerConnectionMode `json:"connectionMode,omitempty"`
}

// +kubebuilder:validation:Enum=UseNodeIP;None
type SourceAddress string

const (
	SourceAddressUseNodeIP SourceAddress = "UseNodeIP"
	SourceAddressNone      SourceAddress = "None"
)

// +kubebuilder:validation:Enum=None;BFDIfDirectlyConnected;BFD
type FailureDetectionMode string

const (
	FailureDetectionModeNone                   FailureDetectionMode = "None"
	FailureDetectionModeBFDIfDirectlyConnected FailureDetectionMode = "BFDIfDirectlyConnected"
	FailureDetectionModeBFD                    FailureDetectionMode = "BFD"
)

// BGPPeerBFD holds the per-peer BFD settings.
type BGPPeerBFD struct {
	// Specifies what to do when BFD reports that the peer is down.  Default value
	// "CloseSession" means to close the BGP session and remove the peer's routes.
	// "GracefulRestart" means to start graceful restart for the peer, which keeps its routes
	// for the restart time.  Use "GracefulRestart" for a peer whose BFD stops when its BGP
	// daemon restarts.
	// +optional
	FailureAction BFDFailureAction `json:"failureAction,omitempty"`

	// Specifies how to tell the peer about a planned restart.  "AdminDown" means that
	// calico-node signals the BFD AdminDown state to the peer before a planned stop, and keeps
	// the BGP session when the peer signals AdminDown.  "None" means neither.  When unset, the
	// signal is "AdminDown" if FailureDetectionMode is "BFD" and "None" otherwise.  Use "None"
	// for a peer that closes the BGP session when it receives AdminDown.
	// +optional
	PlannedRestartSignal BFDPlannedRestartSignal `json:"plannedRestartSignal,omitempty"`
}

// +kubebuilder:validation:Enum=CloseSession;GracefulRestart
type BFDFailureAction string

const (
	BFDFailureActionCloseSession    BFDFailureAction = "CloseSession"
	BFDFailureActionGracefulRestart BFDFailureAction = "GracefulRestart"
)

// +kubebuilder:validation:Enum=AdminDown;None
type BFDPlannedRestartSignal string

const (
	BFDPlannedRestartSignalAdminDown BFDPlannedRestartSignal = "AdminDown"
	BFDPlannedRestartSignalNone      BFDPlannedRestartSignal = "None"
)

// +kubebuilder:validation:Enum=GracefulRestart;LongLivedGracefulRestart
type RestartMode string

const (
	RestartModeGracefulRestart          RestartMode = "GracefulRestart"
	RestartModeLongLivedGracefulRestart RestartMode = "LongLivedGracefulRestart"
)

// +kubebuilder:validation:Enum=Recursive;DirectIfDirectlyConnected
type BIRDGatewayMode string

const (
	BIRDGatewayModeRecursive                 BIRDGatewayMode = "Recursive"
	BIRDGatewayModeDirectIfDirectlyConnected BIRDGatewayMode = "DirectIfDirectlyConnected"
)

// BGPPassword contains ways to specify a BGP password.
type BGPPassword struct {
	// Selects a key of a secret in the node pod's namespace.
	SecretKeyRef *k8sv1.SecretKeySelector `json:"secretKeyRef,omitempty"`
}

// +kubebuilder:validation:Enum=Auto;Self;Keep
type NextHopMode string

const (
	NextHopModeAuto BindMode = "Auto"
	NextHopModeSelf BindMode = "Self"
	NextHopModeKeep BindMode = "Keep"
)

// +kubebuilder:validation:Enum=Auto;Manual
type ReversePeering string

const (
	ReversePeeringAuto   ReversePeering = "Auto"
	ReversePeeringManual ReversePeering = "Manual"
)

// +kubebuilder:validation:Enum=Auto;Active;Passive
type BGPPeerConnectionMode string

const (
	// BGPPeerConnectionModeAuto uses Calico's built-in per-peer selection of active vs passive
	// (the default, and equivalent to leaving the field unset).
	BGPPeerConnectionModeAuto BGPPeerConnectionMode = "Auto"
	// BGPPeerConnectionModeActive means the selected node(s) initiate the BGP TCP connection.
	BGPPeerConnectionModeActive BGPPeerConnectionMode = "Active"
	// BGPPeerConnectionModePassive means the selected node(s) do not initiate the connection; they
	// wait for the far end to initiate.
	BGPPeerConnectionModePassive BGPPeerConnectionMode = "Passive"
)

// NewBGPPeer creates a new (zeroed) BGPPeer struct with the TypeMetadata initialised to the current
// version.
func NewBGPPeer() *BGPPeer {
	return &BGPPeer{
		TypeMeta: metav1.TypeMeta{
			Kind:       KindBGPPeer,
			APIVersion: GroupVersionCurrent,
		},
	}
}
