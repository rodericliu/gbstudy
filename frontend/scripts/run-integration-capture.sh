#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
BACKEND_TMUX="${BACKEND_TMUX:-go-backend}"
GATEWAY_TMUX="${GATEWAY_TMUX:-same-port-gateway}"

restart_backend() {
  local base_url=$1
  tmux -f /exec-daemon/tmux.portal.conf send-keys -t "$BACKEND_TMUX:0.0" C-c
  sleep 2
  tmux -f /exec-daemon/tmux.portal.conf send-keys -t "$BACKEND_TMUX:0.0" \
    "export APP_BASE_URL=$base_url && cd $ROOT/backend && go run ./cmd/server" C-m
  sleep 3
  curl -sf "http://127.0.0.1:8080/healthz" >/dev/null
}

restart_backend "http://127.0.0.1:5173"
cd "$ROOT/frontend"
INTEGRATION_PHASE=dev node scripts/capture-integration-screenshots.mjs

restart_backend "http://127.0.0.1:9080"
tmux -f /exec-daemon/tmux.portal.conf send-keys -t "$GATEWAY_TMUX:0.0" C-c 2>/dev/null || true
sleep 1
tmux -f /exec-daemon/tmux.portal.conf has-session -t "=$GATEWAY_TMUX" 2>/dev/null || \
  tmux -f /exec-daemon/tmux.portal.conf new-session -d -s "$GATEWAY_TMUX" -c "$ROOT/frontend" -- "${SHELL:-bash}" -l
tmux -f /exec-daemon/tmux.portal.conf send-keys -t "$GATEWAY_TMUX:0.0" 'node scripts/serve-same-port.mjs' C-m
sleep 2
curl -sf "http://127.0.0.1:9080/login" >/dev/null

INTEGRATION_PHASE=same_port node scripts/capture-integration-screenshots.mjs