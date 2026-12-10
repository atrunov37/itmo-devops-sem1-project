#!/bin/bash

#docker compose up -d

set -euo pipefail

# Run binary file localy to pass tests on Github CI/CD
./bin/app &

# Deploy to VM via SSH
: "${SERVER_IP:?Not set server ip}"
: "${SSH_PRIVATE_KEY:?not set private key}"

PWD="${GITHUB_WORKSPACE:-$(pwd)}"

ls -al

pwd


SSH_USER="${SSH_USER:-ubuntu}"
REMOTE_DIR="${REMOTE_DIR:-/home/app}"
SSH=(-i "$SSH_PRIVATE_KEY" -o StrictHostKeyChecking=no -o ConnectTimeout=10)

scp "${SSH[@]}" "$PWD/docker-compose.yml" "${SSH_USER}@${SERVER_IP}:${REMOTE_DIR}/"
scp "${SSH[@]}" "$PWD/.env" "${SSH_USER}@${SERVER_IP}:${REMOTE_DIR}/"

ssh "${SSH[@]}" "${SSH_USER}@${SERVER_IP}" bash -s <<'EOF'
set -euo pipefail
cd /home/app

docker-compose pull
docker-compose up -d --force-recreate

docker-compose ps
EOF

echo ${SERVER_IP}