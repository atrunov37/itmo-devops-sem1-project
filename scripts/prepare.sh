#!/bin/bash

set -euo pipefail

#docker build -t go-api .

# Build local binary file to pass tests on Github CI/CD
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
   go build \
   -trimpath \
   -ldflags="-s -w" \
   -o ./bin/app \
   ./