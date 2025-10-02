#!/bin/bash

# Generate Go code from protobuf files

# Ensure we're in the project root
cd "$(dirname "$0")"

# Create output directory
mkdir -p proto/v1/generated

# Clean previous generated files
rm -f proto/v1/generated/*.pb.go

# Get all proto files
PROTO_FILES=$(find proto/v1 -name "*.proto" -not -path "*/generated/*" -exec basename {} \; | sort)

echo $PROTO_FILES

# Generate Go code for types
protoc --proto_path=proto/v1 \
    --go_out=proto/v1/generated \
    --go_opt=paths=source_relative \
    $PROTO_FILES 

# Generate Go code for services  
protoc --proto_path=proto/v1 \
    --go_out=proto/v1/generated \
    --go_opt=paths=source_relative \
    --go-grpc_out=proto/v1/generated \
    --go-grpc_opt=paths=source_relative \
    $PROTO_FILES 

echo "Protobuf code generation complete!"
