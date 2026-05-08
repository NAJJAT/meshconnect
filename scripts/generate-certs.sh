#!/usr/bin/env bash
set -euo pipefail

PROJECT_ROOT="${PROJECT_ROOT:-/opt/meshconnect}"
CERT_DIR="${PROJECT_ROOT}/certs"
COMMON_NAME="${COMMON_NAME:-$(curl -fsS ifconfig.me || hostname -f || echo localhost)}"

mkdir -p "${CERT_DIR}"

openssl req -x509 -newkey rsa:4096 \
  -keyout "${CERT_DIR}/server.key" \
  -out "${CERT_DIR}/server.crt" \
  -days 365 -nodes \
  -subj "/CN=${COMMON_NAME}"

chmod 600 "${CERT_DIR}/server.key"
chmod 644 "${CERT_DIR}/server.crt"

echo "Generated development certificate for ${COMMON_NAME}."
