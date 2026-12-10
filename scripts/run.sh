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

ssh "${SSH[@]}" "${SSH_USER}@${SERVER_IP}" bash -s <<'EOF'
set -euo pipefail
cd /home/app

sudo apt update
sudo apt install -y ca-certificates curl gnupg

sudo install -m 0755 -d /etc/apt/keyrings
sudo curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
sudo chmod a+r /etc/apt/keyrings/docker.asc

echo \
  "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/ubuntu \
  $(. /etc/os-release && echo "$VERSION_CODENAME") stable" | \
  sudo tee /etc/apt/sources.list.d/docker.list > /dev/null

sudo apt install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin

sudo usermod -aG docker ubuntu

docker --version

docker-compose pull
docker-compose up -d --force-recreate

docker-compose ps
EOF

echo ${SERVER_IP}