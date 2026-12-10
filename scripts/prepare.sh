#!/bin/bash

set -euo pipefail

docker build -t go-api .

# CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
#    go build \
#    -trimpath \
#    -ldflags="-s -w" \
#    -o ./bin/app \
#    ./

