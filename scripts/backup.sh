#!/usr/bin/env bash
set -euo pipefail

PROJECT_ROOT="${PROJECT_ROOT:-/opt/meshconnect}"
BACKUP_DIR="${PROJECT_ROOT}/backups"
DB_PATH="${PROJECT_ROOT}/data/meshconnect.db"
STAMP="$(date +%Y-%m-%d_%H-%M-%S)"

mkdir -p "${BACKUP_DIR}"

if [ ! -f "${DB_PATH}" ]; then
  echo "Database not found: ${DB_PATH}"
  exit 1
fi

cp "${DB_PATH}" "${BACKUP_DIR}/meshconnect_backup_${STAMP}.db"
echo "Backup created: ${BACKUP_DIR}/meshconnect_backup_${STAMP}.db"
