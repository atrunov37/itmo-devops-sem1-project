#!/bin/bash

#docker compose up -d

set -euo pipefail

# ./bin/app

docker run --name go-api -p 8080:8080 -d \
  --add-host=host.docker.internal:host-gateway \
  -e POSTGRES_HOST=localhost \
  -e POSTGRES_PORT=5432 \
  -e POSTGRES_DB \
  -e POSTGRES_USER \
  -e POSTGRES_PASSWORD \
  go-api

docker ps -a 

docker logs go-api

curl -v -I http://localhost:8080