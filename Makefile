# Makefile for k8s-snap-api protobuf generation

# Variables
PROTO_DIR := proto/v1
GENERATED_DIR := $(PROTO_DIR)/generated
PROTO_FILES := $(shell find $(PROTO_DIR) -name "*.proto" -not -path "*/generated/*")

# Tools
PROTOC := protoc
PROTOC_GEN_GO := protoc-gen-go
PROTOC_GEN_GO_GRPC := protoc-gen-go-grpc

# Default target
.PHONY: all
all: proto

# Generate protobuf files
.PHONY: proto
proto: clean-proto $(GENERATED_DIR)
	@echo "Generating protobuf files..."
	@$(PROTOC) --proto_path=$(PROTO_DIR) \
		--go_out=$(GENERATED_DIR) \
		--go_opt=paths=source_relative \
		--go-grpc_out=$(GENERATED_DIR) \
		--go-grpc_opt=paths=source_relative \
		$(shell find $(PROTO_DIR) -name "*.proto" -not -path "*/generated/*" -exec basename {} \;)
	@echo "Protobuf code generation complete!"

# Create generated directory if it doesn't exist
$(GENERATED_DIR):
	@mkdir -p $(GENERATED_DIR)

# Clean generated protobuf files
.PHONY: clean-proto
clean-proto:
	@echo "Cleaning generated protobuf files..."
	@rm -f $(GENERATED_DIR)/*.pb.go
	@echo "Cleaned generated protobuf files."

# Clean all generated files and directories
.PHONY: clean
clean: clean-proto
	@echo "Cleaning all generated files..."
	@if [ -d "$(GENERATED_DIR)" ] && [ -z "$$(ls -A $(GENERATED_DIR))" ]; then \
		rmdir $(GENERATED_DIR); \
		echo "Removed empty generated directory."; \
	fi

# Check if required tools are installed
.PHONY: check-tools
check-tools:
	@echo "Checking required tools..."
	@which $(PROTOC) > /dev/null || (echo "Error: protoc not found. Please install protobuf compiler." && exit 1)
	@which $(PROTOC_GEN_GO) > /dev/null || (echo "Error: protoc-gen-go not found. Please install with: go install google.golang.org/protobuf/cmd/protoc-gen-go@latest" && exit 1)
	@which $(PROTOC_GEN_GO_GRPC) > /dev/null || (echo "Error: protoc-gen-go-grpc not found. Please install with: go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest" && exit 1)
	@echo "All required tools are available."

# Install required Go tools
.PHONY: install-tools
install-tools:
	@echo "Installing required Go tools..."
	@go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	@go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	@echo "Go tools installed successfully."

# Show help
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  all           - Generate protobuf files (default)"
	@echo "  proto         - Generate protobuf files"
	@echo "  clean-proto   - Clean generated protobuf files"
	@echo "  clean         - Clean all generated files and empty directories"
	@echo "  check-tools   - Check if required tools are installed"
	@echo "  install-tools - Install required Go protobuf tools"
	@echo "  help          - Show this help message"

# List protobuf files
.PHONY: list-proto
list-proto:
	@echo "Protobuf files found:"
	@find $(PROTO_DIR) -name "*.proto" -not -path "*/generated/*" | sort

# Show status of generated files
.PHONY: status
status:
	@echo "Protobuf generation status:"
	@echo "Proto files: $$(find $(PROTO_DIR) -name '*.proto' -not -path '*/generated/*' | wc -l)"
	@if [ -d "$(GENERATED_DIR)" ]; then \
		echo "Generated .pb.go files: $$(find $(GENERATED_DIR) -name '*.pb.go' | wc -l)"; \
		echo "Generated _grpc.pb.go files: $$(find $(GENERATED_DIR) -name '*_grpc.pb.go' | wc -l)"; \
	else \
		echo "Generated files: 0 (no generated directory)"; \
	fi
