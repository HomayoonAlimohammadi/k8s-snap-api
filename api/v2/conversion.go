package apiv2

import (
	apiv1 "github.com/canonical/k8s-snap-api/api/v1"
	"google.golang.org/protobuf/types/known/structpb"
)

// Conversion functions from v1 API types to v2 protobuf types

// ClusterRoleFromV1 converts a string to ClusterRole enum
func ClusterRoleFromV1(cr apiv1.ClusterRole) ClusterRole {
	switch cr {
	case apiv1.ClusterRoleControlPlane:
		return ClusterRoleControlPlane
	case apiv1.ClusterRoleWorker:
		return ClusterRoleWorker
	default:
		return ClusterRoleUnknown
	}
}

// ClusterRoleToV1 converts a ClusterRole enum to string
func ClusterRoleToV1(role ClusterRole) apiv1.ClusterRole {
	switch role {
	case ClusterRoleControlPlane:
		return apiv1.ClusterRoleControlPlane
	case ClusterRoleWorker:
		return apiv1.ClusterRoleWorker
	default:
		return apiv1.ClusterRoleUnknown
	}
}

// DatastoreRoleFromV1 converts a string to DatastoreRole enum
func DatastoreRoleFromV1(dr apiv1.DatastoreRole) DatastoreRole {
	switch dr {
	case apiv1.DatastoreRoleVoter:
		return DatastoreRoleVoter
	case apiv1.DatastoreRoleStandBy:
		return DatastoreRoleStandBy
	case apiv1.DatastoreRoleSpare:
		return DatastoreRoleSpare
	case apiv1.DatastoreRolePending:
		return DatastoreRolePending
	default:
		return DatastoreRoleUnknown
	}
}

// DatastoreRoleToV1 converts a DatastoreRole enum to string
func DatastoreRoleToV1(role DatastoreRole) apiv1.DatastoreRole {
	switch role {
	case DatastoreRoleVoter:
		return apiv1.DatastoreRoleVoter
	case DatastoreRoleStandBy:
		return apiv1.DatastoreRoleStandBy
	case DatastoreRoleSpare:
		return apiv1.DatastoreRoleSpare
	case DatastoreRolePending:
		return apiv1.DatastoreRolePending
	default:
		return apiv1.DatastoreRoleUnknown
	}
}

// ConvertNodeStatusFromV1 converts v1.NodeStatus to v2.NodeStatus
func ConvertNodeStatusFromV1(v1Status apiv1.NodeStatus) *NodeStatus {
	return &NodeStatus{
		Name:          v1Status.Name,
		Address:       v1Status.Address,
		ClusterRole:   ClusterRoleFromV1(v1Status.ClusterRole),
		DatastoreRole: DatastoreRoleFromV1(v1Status.DatastoreRole),
	}
}

// ConvertNodeStatusToV1 converts v2.NodeStatus to v1.NodeStatus
func ConvertNodeStatusToV1(v2Status *NodeStatus) apiv1.NodeStatus {
	return apiv1.NodeStatus{
		Name:          v2Status.Name,
		Address:       v2Status.Address,
		ClusterRole:   apiv1.ClusterRole(ClusterRoleToV1(v2Status.ClusterRole)),
		DatastoreRole: apiv1.DatastoreRole(DatastoreRoleToV1(v2Status.DatastoreRole)),
	}
}

// ConvertFeatureStatusFromV1 converts v1.FeatureStatus to v2.FeatureStatus
func ConvertFeatureStatusFromV1(v1Status apiv1.FeatureStatus) *FeatureStatus {
	return &FeatureStatus{
		Enabled: v1Status.Enabled,
		Version: v1Status.Version,
		Message: v1Status.Message,
	}
}

// ConvertClusterStatusFromV1 converts v1.ClusterStatus to v2.ClusterStatus
func ConvertClusterStatusFromV1(v1Status apiv1.ClusterStatus) *ClusterStatus {
	members := make([]*NodeStatus, len(v1Status.Members))
	for i, member := range v1Status.Members {
		members[i] = ConvertNodeStatusFromV1(member)
	}

	return &ClusterStatus{
		Ready:         v1Status.Ready,
		Members:       members,
		Config:        ConvertUserFacingClusterConfigFromV1(v1Status.Config),
		Datastore:     ConvertDatastoreFromV1(v1Status.Datastore),
		Dns:           ConvertFeatureStatusFromV1(v1Status.DNS),
		Network:       ConvertFeatureStatusFromV1(v1Status.Network),
		LoadBalancer:  ConvertFeatureStatusFromV1(v1Status.LoadBalancer),
		Ingress:       ConvertFeatureStatusFromV1(v1Status.Ingress),
		Gateway:       ConvertFeatureStatusFromV1(v1Status.Gateway),
		MetricsServer: ConvertFeatureStatusFromV1(v1Status.MetricsServer),
		LocalStorage:  ConvertFeatureStatusFromV1(v1Status.LocalStorage),
	}
}

// ConvertDatastoreFromV1 converts v1.Datastore to v2.Datastore
func ConvertDatastoreFromV1(v1Datastore apiv1.Datastore) *Datastore {
	return &Datastore{
		Type:    v1Datastore.Type,
		Servers: v1Datastore.Servers,
	}
}

// ConvertUserFacingClusterConfigFromV1 converts v1.UserFacingClusterConfig to v2.UserFacingClusterConfig
func ConvertUserFacingClusterConfigFromV1(v1Config apiv1.UserFacingClusterConfig) *UserFacingClusterConfig {
	return &UserFacingClusterConfig{
		Dns:           ConvertDNSConfigFromV1(v1Config.DNS),
		Network:       ConvertNetworkConfigFromV1(v1Config.Network),
		LoadBalancer:  ConvertLoadBalancerConfigFromV1(v1Config.LoadBalancer),
		Ingress:       ConvertIngressConfigFromV1(v1Config.Ingress),
		Gateway:       ConvertGatewayConfigFromV1(v1Config.Gateway),
		MetricsServer: ConvertMetricsServerConfigFromV1(v1Config.MetricsServer),
		LocalStorage:  ConvertLocalStorageConfigFromV1(v1Config.LocalStorage),
	}
}

// ConvertDNSConfigFromV1 converts v1.DNSConfig to v2.DNSConfig
func ConvertDNSConfigFromV1(v1Config apiv1.DNSConfig) *DNSConfig {
	config := &DNSConfig{}
	if v1Config.Enabled != nil {
		config.Enabled = v1Config.Enabled
	}
	if v1Config.ClusterDomain != nil {
		config.ClusterDomain = v1Config.ClusterDomain
	}
	if v1Config.ServiceIP != nil {
		config.ServiceIp = v1Config.ServiceIP
	}
	if v1Config.UpstreamNameservers != nil {
		config.UpstreamNameservers = *v1Config.UpstreamNameservers
	}
	return config
}

// ConvertNetworkConfigFromV1 converts v1.NetworkConfig to v2.NetworkConfig
func ConvertNetworkConfigFromV1(v1Config apiv1.NetworkConfig) *NetworkConfig {
	config := &NetworkConfig{}
	if v1Config.Enabled != nil {
		config.Enabled = v1Config.Enabled
	}
	return config
}

// ConvertLoadBalancerConfigFromV1 converts v1.LoadBalancerConfig to v2.LoadBalancerConfig
func ConvertLoadBalancerConfigFromV1(v1Config apiv1.LoadBalancerConfig) *LoadBalancerConfig {
	config := &LoadBalancerConfig{}
	if v1Config.Enabled != nil {
		config.Enabled = v1Config.Enabled
	}
	if v1Config.CIDRs != nil {
		config.Cidrs = *v1Config.CIDRs
	}
	if v1Config.L2Mode != nil {
		config.L2Mode = v1Config.L2Mode
	}
	if v1Config.L2Interfaces != nil {
		config.L2Interfaces = *v1Config.L2Interfaces
	}
	if v1Config.BGPMode != nil {
		config.BgpMode = v1Config.BGPMode
	}
	if v1Config.BGPLocalASN != nil {
		asn := int32(*v1Config.BGPLocalASN)
		config.BgpLocalAsn = &asn
	}
	if v1Config.BGPPeerAddress != nil {
		config.BgpPeerAddress = v1Config.BGPPeerAddress
	}
	if v1Config.BGPPeerPort != nil {
		port := int32(*v1Config.BGPPeerPort)
		config.BgpPeerPort = &port
	}
	if v1Config.BGPPeerASN != nil {
		asn := int32(*v1Config.BGPPeerASN)
		config.BgpPeerAsn = &asn
	}
	return config
}

// ConvertIngressConfigFromV1 converts v1.IngressConfig to v2.IngressConfig
func ConvertIngressConfigFromV1(v1Config apiv1.IngressConfig) *IngressConfig {
	config := &IngressConfig{}
	if v1Config.Enabled != nil {
		config.Enabled = v1Config.Enabled
	}
	if v1Config.DefaultTLSSecret != nil {
		config.DefaultTlsSecret = v1Config.DefaultTLSSecret
	}
	if v1Config.EnableProxyProtocol != nil {
		config.EnableProxyProtocol = v1Config.EnableProxyProtocol
	}
	return config
}

// ConvertGatewayConfigFromV1 converts v1.GatewayConfig to v2.GatewayConfig
func ConvertGatewayConfigFromV1(v1Config apiv1.GatewayConfig) *GatewayConfig {
	config := &GatewayConfig{}
	if v1Config.Enabled != nil {
		config.Enabled = v1Config.Enabled
	}
	return config
}

// ConvertMetricsServerConfigFromV1 converts v1.MetricsServerConfig to v2.MetricsServerConfig
func ConvertMetricsServerConfigFromV1(v1Config apiv1.MetricsServerConfig) *MetricsServerConfig {
	config := &MetricsServerConfig{}
	if v1Config.Enabled != nil {
		config.Enabled = v1Config.Enabled
	}
	return config
}

// ConvertLocalStorageConfigFromV1 converts v1.LocalStorageConfig to v2.LocalStorageConfig
func ConvertLocalStorageConfigFromV1(v1Config apiv1.LocalStorageConfig) *LocalStorageConfig {
	config := &LocalStorageConfig{}
	if v1Config.Enabled != nil {
		config.Enabled = v1Config.Enabled
	}
	if v1Config.LocalPath != nil {
		config.LocalPath = v1Config.LocalPath
	}
	if v1Config.ReclaimPolicy != nil {
		config.ReclaimPolicy = v1Config.ReclaimPolicy
	}
	if v1Config.Default != nil {
		config.Default = v1Config.Default
	}
	return config
}

// ConvertBootstrapConfigFromV1 converts v1.BootstrapConfig to v2.BootstrapConfig
func ConvertBootstrapConfigFromV1(v1Config apiv1.BootstrapConfig) *BootstrapConfig {
	config := &BootstrapConfig{}

	// Note: v1 BootstrapConfig doesn't have ClusterName field, remove it

	if v1Config.PodCIDR != nil {
		config.PodCidr = v1Config.PodCIDR
	}
	if v1Config.ServiceCIDR != nil {
		config.ServiceCidr = v1Config.ServiceCIDR
	}
	if v1Config.DisableRBAC != nil {
		config.DisableRbac = v1Config.DisableRBAC
	}
	if v1Config.DisableSystemTuning != nil {
		config.DisableSystemTuning = v1Config.DisableSystemTuning
	}
	if v1Config.SecurePort != nil {
		port := int32(*v1Config.SecurePort)
		config.SecurePort = &port
	}
	if v1Config.K8sDqlitePort != nil {
		port := int32(*v1Config.K8sDqlitePort)
		config.K8SDqlitePort = &port
	}

	// Convert ExtraSANs ([]string to map[string]string)
	if len(v1Config.ExtraSANs) > 0 {
		sanMap := make(map[string]string)
		for i, san := range v1Config.ExtraSANs {
			sanMap[string(rune('a'+i))] = san // Use letter keys for simplicity
		}
		config.ExtraSans = sanMap
	}

	// Convert extra args maps
	config.ExtraNodeKubeApiserverArgs = convertStringMap(v1Config.ExtraNodeKubeAPIServerArgs)
	config.ExtraNodeKubeControllerManagerArgs = convertStringMap(v1Config.ExtraNodeKubeControllerManagerArgs)
	config.ExtraNodeKubeSchedulerArgs = convertStringMap(v1Config.ExtraNodeKubeSchedulerArgs)
	config.ExtraNodeKubeProxyArgs = convertStringMap(v1Config.ExtraNodeKubeProxyArgs)
	config.ExtraNodeKubeletArgs = convertStringMap(v1Config.ExtraNodeKubeletArgs)
	config.ExtraNodeContainerdArgs = convertStringMap(v1Config.ExtraNodeContainerdArgs)
	config.ExtraNodeK8SDqliteArgs = convertStringMap(v1Config.ExtraNodeK8sDqliteArgs)
	config.ExtraNodeEtcdArgs = convertStringMap(v1Config.ExtraNodeEtcdArgs)

	// Convert MapStringAny to protobuf Struct
	if v1Config.ExtraNodeContainerdConfig != nil {
		if structValue, err := structpb.NewStruct(map[string]interface{}(v1Config.ExtraNodeContainerdConfig)); err == nil {
			config.ExtraNodeContainerdConfig = structValue
		}
	}

	return config
}

// Helper function to convert map[string]*string to map[string]string
func convertStringMap(input map[string]*string) map[string]string {
	if input == nil {
		return nil
	}
	result := make(map[string]string)
	for k, v := range input {
		if v != nil {
			result[k] = *v
		}
	}
	return result
}

// ConvertBootstrapClusterRequestFromV1 converts v1 request to v2 protobuf request
func ConvertBootstrapClusterRequestFromV1(v1Req apiv1.BootstrapClusterRequest) *BootstrapClusterRequest {
	return &BootstrapClusterRequest{
		Name:    v1Req.Name,
		Address: v1Req.Address,
		Config:  ConvertBootstrapConfigFromV1(v1Req.Config),
		Timeout: DurationToProto(v1Req.Timeout),
	}
}

// ConvertJoinClusterRequestFromV1 converts v1 request to v2 protobuf request
func ConvertJoinClusterRequestFromV1(v1Req apiv1.JoinClusterRequest) *JoinClusterRequest {
	return &JoinClusterRequest{
		Name:    v1Req.Name,
		Address: v1Req.Address,
		Token:   v1Req.Token,
		Config:  v1Req.Config,
		Timeout: DurationToProto(v1Req.Timeout),
	}
}

// ConvertRemoveNodeRequestFromV1 converts v1 request to v2 protobuf request
func ConvertRemoveNodeRequestFromV1(v1Req apiv1.RemoveNodeRequest) *RemoveNodeRequest {
	return &RemoveNodeRequest{
		Name:    v1Req.Name,
		Force:   v1Req.Force,
		Timeout: DurationToProto(v1Req.Timeout),
	}
}
