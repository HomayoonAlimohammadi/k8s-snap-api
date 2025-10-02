package main

import (
	"fmt"
	"log"
	"time"

	apiv1 "github.com/canonical/k8s-snap-api/api/v1"
	apiv2 "github.com/canonical/k8s-snap-api/api/v2"
	"google.golang.org/protobuf/encoding/protojson"
)

func main() {
	// Example 1: Convert from v1 to v2
	fmt.Println("=== Example 1: Converting v1 to v2 ===")

	v1Node := apiv1.NodeStatus{
		Name:          "control-plane-1",
		Address:       "192.168.1.100",
		ClusterRole:   apiv1.ClusterRoleControlPlane,
		DatastoreRole: apiv1.DatastoreRoleVoter,
	}

	v2Node := apiv2.ConvertNodeStatusFromV1(v1Node)
	fmt.Printf("v1 Node: %+v\n", v1Node)
	fmt.Printf("v2 Node: %+v\n", v2Node)

	// Example 2: Create protobuf requests
	fmt.Println("\n=== Example 2: Creating protobuf requests ===")

	bootstrapReq := &apiv2.BootstrapClusterRequest{
		Name:    "my-cluster",
		Address: "192.168.1.100",
		Config: &apiv2.BootstrapConfig{
			PodCidr:     stringPtr("10.1.0.0/16"),
			ServiceCidr: stringPtr("10.152.183.0/24"),
			DisableRbac: boolPtr(false),
			ClusterConfig: &apiv2.UserFacingClusterConfig{
				Dns: &apiv2.DNSConfig{
					Enabled:       boolPtr(true),
					ClusterDomain: stringPtr("cluster.local"),
				},
				Network: &apiv2.NetworkConfig{
					Enabled: boolPtr(true),
				},
			},
		},
		Timeout: apiv2.DurationToProto(5 * time.Minute),
	}

	fmt.Printf("Bootstrap Request: %+v\n", bootstrapReq)

	// Example 3: JSON serialization
	fmt.Println("\n=== Example 3: JSON serialization ===")

	clusterStatus := &apiv2.ClusterStatus{
		Ready: true,
		Members: []*apiv2.NodeStatus{
			{
				Name:          "node-1",
				Address:       "192.168.1.100",
				ClusterRole:   apiv2.ClusterRoleControlPlane,
				DatastoreRole: apiv2.DatastoreRoleVoter,
			},
			{
				Name:        "node-2",
				Address:     "192.168.1.101",
				ClusterRole: apiv2.ClusterRoleWorker,
			},
		},
	}

	// Convert to JSON
	jsonBytes, err := protojson.Marshal(clusterStatus)
	if err != nil {
		log.Fatalf("Failed to marshal to JSON: %v", err)
	}

	fmt.Printf("JSON output:\n%s\n", string(jsonBytes))

	// Example 4: Enum conversions
	fmt.Println("\n=== Example 4: Enum conversions ===")

	role := apiv2.ClusterRoleControlPlane
	roleStr := apiv2.ClusterRoleToV1(role)
	roleBack := apiv2.ClusterRoleFromV1(roleStr)

	fmt.Printf("Enum: %v -> String: %s -> Enum: %v\n", role, roleStr, roleBack)
}

func stringPtr(s string) *string {
	return &s
}

func boolPtr(b bool) *bool {
	return &b
}
