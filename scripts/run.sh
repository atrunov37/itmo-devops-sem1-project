#!/bin/bash

set -euo pipefail

# ==================== КОНФИГУРАЦИЯ ====================
VM_NAME="app-server)"
ZONE="ru-central1-a"
SUBNET_NAME="default-${ZONE}"
SSH_KEY_PATH="$HOME/.ssh/id_ed25519.pub"
VM_USER="yc-user"

APP_SOURCE_DIR="./app"
REMOTE_APP_DIR="/home/${VM_USER}/app"
COMPOSE_FILE="docker-compose.yml"

# ==================== 1. СОЗДАНИЕ ВМ ====================
echo "Create virtual machine ${VM_NAME} in the ${ZONE}..."

yc compute instance create \
  --name "${VM_NAME}" \
  --zone "${ZONE}" \
  --cores 2 \
  --memory 4G \
  --core-fraction 100 \
  --create-boot-disk image-folder-id=standard-images,image-family=ubuntu-2204-lts,size=20 \
  --network-interface "subnet-name=${SUBNET_NAME},nat-ip-version=ipv4" \
  --ssh-key "${SSH_KEY_PATH}"

echo "Get public ip address."

PUBLIC_IP=$(yc compute instance get "${VM_NAME}" --format=json | jq -r '.network_interfaces[0].primary_v4_address.one_to_one_nat.address')

if [[ -z "${PUBLIC_IP}" || "${PUBLIC_IP}" == "null" ]]; then
  echo "Could not get public ip for the ${VM_NAME}" >&2
  exit 1
fi

echo "VM is created. Public ip is: ${PUBLIC_IP}"

for i in {1..60}; do
  if ssh -o StrictHostKeyChecking=no -o ConnectTimeout=5 -i "${SSH_KEY_PATH%.pub}" "${VM_USER}@${PUBLIC_IP}" "echo ok" &>/dev/null; then
    echo "SSH is available"
    break
  fi
  if [[ $i -eq 30 ]]; then
    echo "SSH connection timeout" >&2
    exit 1
  fi
  sleep 5
done

ssh -o StrictHostKeyChecking=no -i "${SSH_KEY_PATH%.pub}" "${VM_USER}@${PUBLIC_IP}" bash <<'EOF'

set -euo pipefail

sudo apt-get update -qq
sudo apt-get install -y -qq docker.io docker-compose-plugin

sudo usermod -aG docker "$USER"

EOF

ssh -o StrictHostKeyChecking=no -i "${SSH_KEY_PATH%.pub}" "${VM_USER}@${PUBLIC_IP}" "mkdir -p ${REMOTE_APP_DIR}"

rsync -az --delete -e "ssh -o StrictHostKeyChecking=no -i ${SSH_KEY_PATH%.pub}" "${APP_SOURCE_DIR}/" "${VM_USER}@${PUBLIC_IP}:${REMOTE_APP_DIR}/"

ssh -o StrictHostKeyChecking=no -i "${SSH_KEY_PATH%.pub}" "${VM_USER}@${PUBLIC_IP}" bash <<EOF

set -euo pipefail

cd "${REMOTE_APP_DIR}"

sudo docker compose down || true

sudo docker compose -f "${COMPOSE_FILE}" up --build -d
EOF

echo "IP address is ${PUBLIC_IP}"