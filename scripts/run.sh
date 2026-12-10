#!/bin/bash

#docker compose up -d

set -euo pipefail

# ./bin/app

docker run --name go-api --network host -d \
  -e POSTGRES_HOST \
  -e POSTGRES_PORT \
  -e POSTGRES_DB \
  -e POSTGRES_USER \
  -e POSTGRES_PASSWORD \
  go-api

curl -v -I http://localhost:8080

docker logs go-api || true