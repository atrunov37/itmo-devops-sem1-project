#!/bin/bash

#docker compose up -d

set -euo pipefail

# ./bin/app

docker run --name go-api -d -p 8080:8080 go-api

curl -v -I http://localhost:8080