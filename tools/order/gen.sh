#!/bin/bash
echo "🛵  generating grpc"

protoc \
  --go_out=paths=source_relative:./grpc/gen \
  --go-grpc_out=paths=source_relative:./grpc/gen \
  order.proto

echo "👍 grpc changed"