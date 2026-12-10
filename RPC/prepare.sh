#!/usr/bin/env bash
set -euo pipefail
protoc -I proto \
  --go_out=sathelperapp --go_opt=paths=source_relative \
  --go-grpc_out=sathelperapp --go-grpc_opt=paths=source_relative \
  proto/main.proto
