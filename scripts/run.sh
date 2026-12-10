#!/bin/bash

#docker compose up -d

set -euo pipefail

# ./bin/app

docker run --name go-api -p 8080:8080 -d \
  -e POSTGRES_HOST \
  -e POSTGRES_PORT \
  -e POSTGRES_DB \
  -e POSTGRES_USER \
  -e POSTGRES_PASSWORD \
  go-api

docker ps -a 

docker logs go-api

curl -v -I http://localhost:8080