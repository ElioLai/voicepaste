#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
RECEIVER_DIR="$ROOT_DIR/windows-receiver"
TOKEN="smoketest"
PORT="${VOICEPASTE_SMOKE_PORT:-9891}"
LOG_FILE="$(mktemp -t voicepaste-smoke.XXXXXX.log)"

cleanup() {
  if [[ -n "${RECEIVER_PID:-}" ]] && kill -0 "$RECEIVER_PID" >/dev/null 2>&1; then
    kill "$RECEIVER_PID" >/dev/null 2>&1 || true
    wait "$RECEIVER_PID" >/dev/null 2>&1 || true
  fi
  rm -f "$LOG_FILE"
}
trap cleanup EXIT

cd "$RECEIVER_DIR"
go run ./cmd/voicepaste -host 127.0.0.1 -port "$PORT" -token "$TOKEN" -dry-run=true >"$LOG_FILE" 2>&1 &
RECEIVER_PID="$!"

for _ in {1..30}; do
  if curl -fsS "http://127.0.0.1:$PORT/health" >/dev/null 2>&1; then
    break
  fi
  sleep 0.2
done

curl -fsS "http://127.0.0.1:$PORT/health" | grep -q '"ready"'
curl -fsS "http://127.0.0.1:$PORT/info" | grep -q '"version":"0.2.0"'
curl -fsS "http://127.0.0.1:$PORT/auth-check" -H "Authorization: Bearer $TOKEN" | grep -q '"authorized"'

wrong_status="$(curl -sS -o /dev/null -w '%{http_code}' "http://127.0.0.1:$PORT/auth-check" -H "Authorization: Bearer wrong")"
if [[ "$wrong_status" != "401" ]]; then
  echo "Expected /auth-check with wrong token to return 401, got $wrong_status"
  exit 1
fi

curl -fsS \
  -X POST "http://127.0.0.1:$PORT/paste" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  --data '{"text":"smoke test","suffix":"space","paste":true}' | grep -q '"ok":true'

discovery_response="$(printf 'VOICEPASTE_DISCOVER_V1' | nc -u -w 1 127.0.0.1 "$PORT")"
echo "$discovery_response" | grep -q '"VOICEPASTE_RECEIVER_V1"'
echo "$discovery_response" | grep -q "\"port\":$PORT"

echo "VoicePaste protocol smoke test passed on port $PORT."
