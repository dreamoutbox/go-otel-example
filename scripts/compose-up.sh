#!/usr/bin/env bash
# Build and start the whole stack. Usage: ./scripts/compose-up.sh
set -euo pipefail
cd "$(dirname "$0")/.."
docker compose up -d --build
echo "Grafana: http://localhost:3000  Service A: http://localhost:8080/hello"
