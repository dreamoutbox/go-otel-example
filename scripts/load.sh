#!/usr/bin/env bash
# Send traffic to service A so dashboards have data. 
# Usage: 
# ./scripts/load.sh [count]
set -euo pipefail
count="${1:-100}"
for i in $(seq 1 "$count"); do
  curl -s -o /dev/null -w "%{http_code}\n" "http://localhost:8080/hello?name=user$i"
  sleep 0.2
done
