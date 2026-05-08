#!/usr/bin/env bash
set -euo pipefail

PROJECT_ROOT="${PROJECT_ROOT:-/opt/meshconnect}"

cd "${PROJECT_ROOT}"

echo "Building MeshConnect containers..."
docker compose build

echo "Starting MeshConnect..."
docker compose up -d

echo "Current status:"
docker compose ps
