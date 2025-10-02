# k8s-snap-api

This package contains API definitions for k8sd API used in [Canonical Kubernetes](https://github.com/canonical/k8s-snap).

## API Versions

- **v1** (`api/v1`): Original JSON-based API definitions
- **v2** (`api/v2`): Protocol Buffers (protobuf) based API with gRPC support

## Protocol Buffers Support

This repository now includes full Protocol Buffers support with:
- Type-safe API definitions
- gRPC service interfaces  
- Cross-language compatibility
- Efficient binary serialization
- Backward compatibility with v1 JSON API

See [PROTOBUF_MIGRATION.md](PROTOBUF_MIGRATION.md) for detailed migration guide and usage examples.
