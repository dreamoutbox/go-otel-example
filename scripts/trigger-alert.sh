#!/usr/bin/env bash
# Send guaranteed-failing requests to service A and poll Grafana until the
# "High 5xx error rate" alert fires.
#
# Usage:
#   ./scripts/trigger-alert.sh [timeout_seconds]
#
# Example:
#   ./scripts/trigger-alert.sh
#   ./scripts/trigger-alert.sh 120
set -euo pipefail

timeout_seconds="${1:-90}"
alert_name="High 5xx error rate"
grafana_alerts_url="http://localhost:3000/api/prometheus/grafana/api/v1/alerts"
target_url="http://localhost:8080/hello?name=alert-test&fail=true"

if ! command -v jq >/dev/null 2>&1; then
  echo "jq is required to parse Grafana alert state" >&2
  exit 1
fi

deadline=$((SECONDS + timeout_seconds))
echo "Triggering '${alert_name}' via ${target_url} (timeout: ${timeout_seconds}s)"

last_response=""
while (( SECONDS < deadline )); do
  # Send a short burst so the 1m error-rate window stays well above 5%.
  status=$(curl -sS -o /dev/null -w "%{http_code}" "$target_url")
  echo "[${SECONDS}s] GET /hello?fail=true -> ${status}"

  last_response=$(curl -sf "$grafana_alerts_url" || true)
  if [[ -n "$last_response" ]]; then
    matching=$(jq -r --arg name "$alert_name" '
      .data.alerts[]?
      | select(.labels.alertname == $name)
      | "\(.labels.service_name // "unknown"): \(.state) (value=\(.value // "n/a"))"
    ' <<< "$last_response")

    if [[ -n "$matching" ]]; then
      echo "$matching"
    else
      echo "  alert state: waiting for evaluation"
    fi

    firing=$(jq -r --arg name "$alert_name" '
      [.data.alerts[]? | select(.labels.alertname == $name and (.state == "Alerting" or .state == "firing"))]
      | length
    ' <<< "$last_response")
    if (( firing > 0 )); then
      echo "Alert '${alert_name}' is firing. View: http://localhost:3000/alerting/list"
      exit 0
    fi
  fi

  sleep 2
done

echo "Timed out after ${timeout_seconds}s waiting for '${alert_name}' to fire." >&2
echo "Last Grafana response: ${last_response}" >&2
exit 1
