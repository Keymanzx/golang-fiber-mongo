#!/bin/bash

# Create proto output directory
mkdir -p proto/user

# Generate Go code from proto file
protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    proto/user.proto

echo "✅ Proto files generated successfully"