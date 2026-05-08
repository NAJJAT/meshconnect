#!/usr/bin/env bash
set -euo pipefail

PROJECT_ROOT="/opt/meshconnect"
TIMEZONE="${TIMEZONE:-Europe/Brussels}"

if [ "$(id -u)" -ne 0 ]; then
  echo "Run this script as root."
  exit 1
fi

echo "Updating system packages..."
apt update
apt upgrade -y

echo "Installing base tools..."
apt install -y curl wget git ufw fail2ban unzip openssl ca-certificates

echo "Setting timezone to ${TIMEZONE}..."
timedatectl set-timezone "${TIMEZONE}"

if ! command -v docker >/dev/null 2>&1; then
  echo "Installing Docker..."
  curl -fsSL https://get.docker.com | sh
fi

apt install -y docker-compose-plugin
systemctl enable docker
systemctl start docker

echo "Configuring firewall..."
ufw default deny incoming
ufw default allow outgoing
ufw allow 22/tcp
ufw allow 80/tcp
ufw allow 443/tcp
ufw allow 8443/tcp
ufw --force enable
ufw status verbose

echo "Creating project directories..."
mkdir -p "${PROJECT_ROOT}"/{certs,data/files,logs,backups,server,dashboard,client-templates,fail2ban/filter.d}

echo "MeshConnect VPS base setup complete at ${PROJECT_ROOT}."
