#!/usr/bin/env bash
# Stop the stack and remove volumes. Usage: ./scripts/compose-down.sh
set -euo pipefail
cd "$(dirname "$0")/.."
docker compose down -v
