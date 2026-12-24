#!/usr/bin/env bash
# Build and start the whole stack. Usage: ./scripts/compose-up.sh
set -euo pipefail
cd "$(dirname "$0")/.."
docker compose up -d --build
echo "Grafana:          http://localhost:3000/d/otel-example/otel-example"
echo "Traces Drilldown: http://localhost:3000/a/grafana-exploretraces-app/explore"
echo "Logs Drilldown:   http://localhost:3000/a/grafana-lokiexplore-app/explore"
echo "Alerts:           http://localhost:3000/alerting/list"
echo "Service A:        http://localhost:8080/hello"
