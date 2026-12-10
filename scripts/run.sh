#!/bin/bash

#docker compose up -d

set -euo pipefail

: "${POSTGRES_HOST:?POSTGRES_HOST is required}"
: "${POSTGRES_PORT:?POSTGRES_PORT is required}"
: "${POSTGRES_DB:?POSTGRES_DB is required}"
: "${POSTGRES_USER:?POSTGRES_USER is required}"
: "${POSTGRES_PASSWORD:?POSTGRES_PASSWORD is required}"

./bin/app &

# docker run --name go-api -p 8080:8080 -d \
#   --add-host=host.docker.internal:host-gateway \
#   -e POSTGRES_HOST=localhost \
#   -e POSTGRES_PORT=5432 \
#   -e POSTGRES_DB \
#   -e POSTGRES_USER \
#   -e POSTGRES_PASSWORD \
#   go-api

# docker ps -a 

# docker logs go-api

ps aux | grep -v grep | grep -E 'bin/app|go-api'

ss -tlnp | grep -E ':(8080|8081|8000|3000)\b' || echo "ничего не слушает"

grep -rn 'ListenAndServe\|:8080\|PORT' --include='*.go' .

curl -v -I http://localhost:8080

curl -s -D - "http://localhost:8080/api/v0/prices?start=2024-01-01&end=2024-01-31&min=3&max=10" | head -c 500