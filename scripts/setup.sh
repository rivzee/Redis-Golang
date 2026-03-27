#!/usr/bin/env bash
# scripts/setup.sh — initial project setup helper
set -euo pipefail

echo "==> Copying .env.example to .env (if not already present)"
if [ ! -f .env ]; then
  cp .env.example .env
  echo "    .env created — please edit it before running the server."
else
  echo "    .env already exists, skipping."
fi

echo "==> Downloading Go module dependencies"
go mod download

echo "==> Setup complete."
