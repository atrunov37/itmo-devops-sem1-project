#!/bin/bash

#docker compose up -d

set -euo pipefail

# Run binary file localy to pass tests on Github CI/CD
./bin/app &

SERVER_IP=${{secrets.SERVER_IP}}
SSH_PRIVATE_KEY=${{secrets.SSH_PRIVATE_KEY}}

# Deploy to VM via SSH
: "${SERVER_IP:?Not set server ip}"
: "${SSH_PRIVATE_KEY:?not set private key}"

SSH_USER="${SSH_USER:-ubuntu}"
REMOTE_DIR="${REMOTE_DIR:-/home/app}"
SSH=(-i "$SSH_PRIVATE_KEY" -o StrictHostKeyChecking=no -o ConnectTimeout=10)

scp "${SSH[@]}" docker-compose.yml "${SSH_USER}@${SERVER_IP}:${REMOTE_DIR}/"
scp "${SSH[@]}" .env "${SSH_USER}@${SERVER_IP}:${REMOTE_DIR}/"

ssh "${SSH[@]}" "${SSH_USER}@${SERVER_IP}" bash -s <<'EOF'
set -euo pipefail
cd /home/app

docker-compose pull
docker-compose up -d --force-recreate

docker-compose ps
EOF

echo ${SERVER_IP}