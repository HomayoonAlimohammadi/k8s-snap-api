# K8s Snap API - Protocol Buffers Migration

This repository has been successfully converted from JSON-based API to Protocol Buffers (protobuf) while maintaining backward compatibility.

## What Changed

### New Structure
- **`proto/v1/`**: Contains the protobuf definitions (`.proto` files)
- **`proto/v1/generated/`**: Contains the generated Go code from protobuf files
- **`api/v2/`**: New protobuf-based API package that re-exports generated types for easier usage
- **`api/v1/`**: Original JSON-based API (kept for backward compatibility)

### Files Added
- `proto/v1/types.proto`: Core type definitions (NodeStatus, ClusterStatus, configurations, etc.)
- `proto/v1/service.proto`: gRPC service definitions for K8sSnapAPI and ClusterAPI
- `proto/v1/generated/*.pb.go`: Generated Go code from protobuf files
- `api/v2/types.go`: Re-exports protobuf types for cleaner API usage
- `api/v2/conversion.go`: Conversion functions between v1 and v2 APIs
- `api/v2/helpers.go`: Helper functions for working with protobuf types
- `api/v2/rpc_constants.go`: RPC path constants
- `generate_proto.sh`: Script to regenerate protobuf Go code

## Key Benefits

1. **Type Safety**: Protobuf provides strong typing and validation
2. **Performance**: Binary serialization is more efficient than JSON
3. **Cross-Language Support**: Protobuf definitions can generate code for multiple languages
4. **Backward Compatibility**: v1 API remains unchanged
5. **Schema Evolution**: Protobuf supports backward/forward compatible schema changes
6. **gRPC Support**: Built-in support for gRPC services

## Usage

### Using the v2 Protobuf API

```go
import "github.com/canonical/k8s-snap-api/api/v2"

// Create a cluster status request
req := &apiv2.ClusterStatusRequest{}

// Convert from v1 to v2
v1Status := apiv1.NodeStatus{
    Name: "node1",
    Address: "192.168.1.100",
    ClusterRole: apiv1.ClusterRoleControlPlane,
}
v2Status := apiv2.ConvertNodeStatusFromV1(v1Status)
```

### Generating Protobuf Code

To regenerate the protobuf Go code after making changes to `.proto` files:

```bash
./generate_proto.sh
```

### Using gRPC Services

```go
import (
    "context"
    "google.golang.org/grpc"
    apiv2 "github.com/canonical/k8s-snap-api/api/v2"
)

// Create a gRPC client
conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
if err != nil {
    log.Fatal(err)
}
defer conn.Close()

client := apiv2.NewK8sSnapAPIClient(conn)

// Call a method
resp, err := client.GetClusterStatus(context.Background(), &apiv2.ClusterStatusRequest{})
```

## Migration Guide

### For API Consumers

1. **Gradual Migration**: Start using `api/v2` package for new code
2. **Conversion**: Use provided conversion functions to migrate data between v1 and v2
3. **Types**: All v1 types have equivalent v2 protobuf types
4. **JSON Support**: Protobuf types support JSON marshaling/unmarshaling

### For API Providers

1. **gRPC Services**: Implement the generated service interfaces
2. **HTTP Gateway**: Consider using grpc-gateway for HTTP/JSON endpoints
3. **Validation**: Leverage protobuf validation features

## Type Mappings

| v1 Type | v2 Type | Notes |
|---------|---------|--------|
| `apiv1.NodeStatus` | `apiv2.NodeStatus` | Direct mapping |
| `apiv1.ClusterStatus` | `apiv2.ClusterStatus` | Direct mapping |
| `apiv1.ClusterRole` | `apiv2.ClusterRole` | Enum with conversion helpers |
| `apiv1.BootstrapConfig` | `apiv2.BootstrapConfig` | Some fields restructured |
| `time.Duration` | `google.protobuf.Duration` | Use helper functions |

## Service Definitions

### K8sSnapAPI Service
- Cluster management (bootstrap, join, remove)
- Node operations
- Configuration management
- Certificate operations
- Authentication
- Snap management

### ClusterAPI Service
- Subset of K8sSnapAPI for CAPI integration
- Join token management
- Node removal
- Certificate operations

## Development

### Dependencies
- `protoc` (Protocol Buffer compiler)
- `protoc-gen-go` (Go protobuf plugin)
- `protoc-gen-go-grpc` (Go gRPC plugin)

### Building
```bash
go mod tidy
./generate_proto.sh
go build ./...
```

### Testing
```bash
go test ./...
```

## Compatibility

- **v1 API**: Fully preserved, no breaking changes
- **v2 API**: New protobuf-based API
- **JSON**: v2 types support JSON serialization for REST APIs
- **gRPC**: Native gRPC support for high-performance scenarios

This migration provides a solid foundation for future API evolution while maintaining all existing functionality.
