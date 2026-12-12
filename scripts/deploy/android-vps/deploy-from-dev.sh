#!/bin/bash
# ==============================================================================
# deploy-from-dev.sh — deploy FocusProject lên Android VPS TỪ MÁY DEV (1 lệnh).
# Dùng sau khi CI đã build + publish release "deploy-latest" (push main).
# Flow: SSH vào phone (Tailscale) → phone tự curl artifact từ GitHub release
#       qua mạng của nó → backup → pm2 restart → health check.
# Usage: ./deploy-from-dev.sh [release-tag]   (mặc định deploy-latest)
# Cấu hình qua env (mặc định khớp setup hiện tại):
#   FOCUS_VPS_HOST (100.94.18.108), FOCUS_VPS_PORT (2222),
#   FOCUS_VPS_USER (deploy), FOCUS_VPS_KEY (~/.ssh/focusproject-deploy-ci)
# ==============================================================================
set -euo pipefail

TAG="${1:-deploy-latest}"
HOST="${FOCUS_VPS_HOST:-100.94.18.108}"
PORT="${FOCUS_VPS_PORT:-2222}"
USER="${FOCUS_VPS_USER:-deploy}"
KEY="${FOCUS_VPS_KEY:-$HOME/.ssh/focusproject-deploy-ci}"

echo "Deploy $TAG → $USER@$HOST:$PORT"
exec ssh -i "$KEY" -o IdentitiesOnly=yes -o BatchMode=yes -o ConnectTimeout=15 \
    -p "$PORT" "$USER@$HOST" \
    "bash ~/scripts/deploy.sh --pull $TAG && ~/scripts/focus-services.sh status"
