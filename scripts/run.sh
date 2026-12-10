#!/bin/bash

#docker compose up -d

set -euo pipefail

# Run binary file localy to pass tests on Github CI/CD
./bin/app &

# Deploy to VM via SSH
: "${SERVER_IP:?Not set server ip}"
: "${SSH_KEY_PATH:?not set private key path}"

PWD="${GITHUB_WORKSPACE:-$(pwd)}"

ls -al

pwd


SSH_USER="ubuntu"
REMOTE_DIR="/home/app"
SSH=(-i "$SSH_KEY_PATH" -o StrictHostKeyChecking=no -o ConnectTimeout=10)

scp "${SSH[@]}" "$PWD/compose.yaml" "${SSH_USER}@${SERVER_IP}:${REMOTE_DIR}/"
scp "${SSH[@]}" "$PWD/.env" "${SSH_USER}@${SERVER_IP}:${REMOTE_DIR}/"
scp "${SSH[@]}" "$PWD/go-api.tar" "${SSH_USER}@${SERVER_IP}:/tmp/go-api.tar"

ssh "${SSH[@]}" "${SSH_USER}@${SERVER_IP}" bash -s <<'EOF'
set -euo pipefail
cd /home/app

sudo apt update
sudo apt install -y ca-certificates curl gnupg
sudo apt-get install -y docker.io docker-compose-v2

sudo usermod -aG docker ubuntu

docker --version

docker load -i /tmp/go-api.tar && rm -f /tmp/go-api.tar

docker compose pull
docker compose up -d --force-recreate

docker compose ps
EOF

echo ${SERVER_IP}