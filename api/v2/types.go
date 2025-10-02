package apiv2

import (
	pbv1 "github.com/canonical/k8s-snap-api/proto/v1/generated"
)

// Re-export all protobuf types for cleaner API usage

// Enums
type ClusterRole = pbv1.ClusterRole
type DatastoreRole = pbv1.DatastoreRole

// Enum constants
const (
	ClusterRoleUnknown      = pbv1.ClusterRole_CLUSTER_ROLE_UNKNOWN
	ClusterRoleControlPlane = pbv1.ClusterRole_CLUSTER_ROLE_CONTROL_PLANE
	ClusterRoleWorker       = pbv1.ClusterRole_CLUSTER_ROLE_WORKER

	DatastoreRoleUnknown = pbv1.DatastoreRole_DATASTORE_ROLE_UNKNOWN
	DatastoreRoleVoter   = pbv1.DatastoreRole_DATASTORE_ROLE_VOTER
	DatastoreRoleStandBy = pbv1.DatastoreRole_DATASTORE_ROLE_STAND_BY
	DatastoreRoleSpare   = pbv1.DatastoreRole_DATASTORE_ROLE_SPARE
	DatastoreRolePending = pbv1.DatastoreRole_DATASTORE_ROLE_PENDING
)

// Core Types
type NodeStatus = pbv1.NodeStatus
type FeatureStatus = pbv1.FeatureStatus
type Datastore = pbv1.Datastore
type ClusterStatus = pbv1.ClusterStatus
type CertificateStatus = pbv1.CertificateStatus
type CertificateAuthorityStatus = pbv1.CertificateAuthorityStatus

// Configuration Types
type DNSConfig = pbv1.DNSConfig
type NetworkConfig = pbv1.NetworkConfig
type LoadBalancerConfig = pbv1.LoadBalancerConfig
type IngressConfig = pbv1.IngressConfig
type GatewayConfig = pbv1.GatewayConfig
type MetricsServerConfig = pbv1.MetricsServerConfig
type LocalStorageConfig = pbv1.LocalStorageConfig
type UserFacingClusterConfig = pbv1.UserFacingClusterConfig
type UserFacingDatastoreConfig = pbv1.UserFacingDatastoreConfig

// Join Configuration Types
type BootstrapConfig = pbv1.BootstrapConfig
type ControlPlaneJoinConfig = pbv1.ControlPlaneJoinConfig
type WorkerNodeJoinConfig = pbv1.WorkerNodeJoinConfig

// Kubernetes Token Review Types
type TokenReview = pbv1.TokenReview
type TokenReviewSpec = pbv1.TokenReviewSpec
type TokenReviewStatus = pbv1.TokenReviewStatus
type TokenReviewStatusUserInfo = pbv1.TokenReviewStatusUserInfo
type StringList = pbv1.StringList

// Request/Response Types for RPC methods

// Bootstrap Cluster
type BootstrapClusterRequest = pbv1.BootstrapClusterRequest
type BootstrapClusterResponse = pbv1.BootstrapClusterResponse

// Cluster Status
type ClusterStatusRequest = pbv1.ClusterStatusRequest
type ClusterStatusResponse = pbv1.ClusterStatusResponse

// Node Status
type NodeStatusRequest = pbv1.NodeStatusRequest
type NodeStatusResponse = pbv1.NodeStatusResponse

// Join Cluster
type JoinClusterRequest = pbv1.JoinClusterRequest
type JoinClusterResponse = pbv1.JoinClusterResponse

// Remove Node
type RemoveNodeRequest = pbv1.RemoveNodeRequest
type RemoveNodeResponse = pbv1.RemoveNodeResponse

// Get Join Token
type GetJoinTokenRequest = pbv1.GetJoinTokenRequest
type GetJoinTokenResponse = pbv1.GetJoinTokenResponse

// Cluster Configuration
type GetClusterConfigRequest = pbv1.GetClusterConfigRequest
type GetClusterConfigResponse = pbv1.GetClusterConfigResponse
type SetClusterConfigRequest = pbv1.SetClusterConfigRequest
type SetClusterConfigResponse = pbv1.SetClusterConfigResponse

// KubeConfig
type KubeConfigRequest = pbv1.KubeConfigRequest
type KubeConfigResponse = pbv1.KubeConfigResponse

// Worker Join Info
type GetWorkerJoinInfoRequest = pbv1.GetWorkerJoinInfoRequest
type GetWorkerJoinInfoResponse = pbv1.GetWorkerJoinInfoResponse

// Certificates
type CertificatesStatusRequest = pbv1.CertificatesStatusRequest
type CertificatesStatusResponse = pbv1.CertificatesStatusResponse
type CertificatesExpiryRequest = pbv1.CertificatesExpiryRequest
type CertificatesExpiryResponse = pbv1.CertificatesExpiryResponse

// Certificate Refresh
type RefreshCertificatesPlanRequest = pbv1.RefreshCertificatesPlanRequest
type RefreshCertificatesPlanResponse = pbv1.RefreshCertificatesPlanResponse
type RefreshCertificatesPlan = pbv1.RefreshCertificatesPlan
type RefreshCertificatesRunRequest = pbv1.RefreshCertificatesRunRequest
type RefreshCertificatesRunResponse = pbv1.RefreshCertificatesRunResponse
type RefreshCertificatesUpdateRequest = pbv1.RefreshCertificatesUpdateRequest
type RefreshCertificatesUpdateResponse = pbv1.RefreshCertificatesUpdateResponse

// Kubernetes Auth Tokens
type GenerateKubernetesAuthTokenRequest = pbv1.GenerateKubernetesAuthTokenRequest
type GenerateKubernetesAuthTokenResponse = pbv1.GenerateKubernetesAuthTokenResponse
type RevokeKubernetesAuthTokenRequest = pbv1.RevokeKubernetesAuthTokenRequest
type RevokeKubernetesAuthTokenResponse = pbv1.RevokeKubernetesAuthTokenResponse

// Snap Management
type SnapRefreshRequest = pbv1.SnapRefreshRequest
type SnapRefreshResponse = pbv1.SnapRefreshResponse
type SnapRefreshStatusRequest = pbv1.SnapRefreshStatusRequest
type SnapRefreshStatusResponse = pbv1.SnapRefreshStatusResponse

// ClusterAPI Types
type ClusterAPIGetJoinTokenRequest = pbv1.ClusterAPIGetJoinTokenRequest
type ClusterAPIGetJoinTokenResponse = pbv1.ClusterAPIGetJoinTokenResponse
type ClusterAPIRemoveNodeRequest = pbv1.ClusterAPIRemoveNodeRequest
type ClusterAPIRemoveNodeResponse = pbv1.ClusterAPIRemoveNodeResponse
type ClusterAPISetAuthTokenRequest = pbv1.ClusterAPISetAuthTokenRequest
type ClusterAPISetAuthTokenResponse = pbv1.ClusterAPISetAuthTokenResponse
type ClusterAPIApproveWorkerCSRRequest = pbv1.ClusterAPIApproveWorkerCSRRequest
type ClusterAPIApproveWorkerCSRResponse = pbv1.ClusterAPIApproveWorkerCSRResponse
type ClusterAPICertificatesPlanRequest = pbv1.ClusterAPICertificatesPlanRequest
type ClusterAPICertificatesPlanResponse = pbv1.ClusterAPICertificatesPlanResponse
type ClusterAPICertificatesRunRequest = pbv1.ClusterAPICertificatesRunRequest
type ClusterAPICertificatesRunResponse = pbv1.ClusterAPICertificatesRunResponse

// Service interfaces
type K8sSnapAPIClient = pbv1.K8SSnapAPIClient
type K8sSnapAPIServer = pbv1.K8SSnapAPIServer
type ClusterAPIClient = pbv1.ClusterAPIClient
type ClusterAPIServer = pbv1.ClusterAPIServer

// Service constructors
var NewK8sSnapAPIClient = pbv1.NewK8SSnapAPIClient
var NewClusterAPIClient = pbv1.NewClusterAPIClient
