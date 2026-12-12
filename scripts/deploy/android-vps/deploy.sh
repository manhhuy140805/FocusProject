#!/bin/bash
# ==============================================================================
# Script: deploy.sh — server-side deploy cho FocusProject (Vikunja) trên Android VPS
# Chạy BÊN TRONG Ubuntu PRoot (do GitHub Actions gọi qua SSH, hoặc chạy tay).
# Usage: ./deploy.sh <path-to-artifact.tar.gz>   — deploy từ file artifact có sẵn
#        ./deploy.sh --pull <release-tag>        — tự tải artifact từ GitHub Release
# Artifact: tar.gz chứa ./vikunja (binary arm64). Repo phải public (tải không cần token).
# ==============================================================================
set -euo pipefail

export PATH="/usr/local/bin:/usr/bin:/bin:$PATH"
export HOME="/home/deploy"

GITHUB_REPO="manhhuy140805/FocusProject"
APP_DIR="$HOME/projects/focus-project"
BACKUP_DIR="$HOME/backups"
LOG_DIR="$HOME/logs"
BIN="$APP_DIR/vikunja"
APP_PORT="3456"
KEEP_BACKUPS="5"

MODE="${1:-}"
if [ "$MODE" = "--pull" ]; then
    TAG="${2:-deploy-latest}"
    mkdir -p "$HOME/incoming"
    ARTIFACT="$HOME/incoming/vikunja-arm64.tar.gz"
    URL="https://github.com/$GITHUB_REPO/releases/download/$TAG/vikunja-arm64.tar.gz"
    echo "Pulling artifact from $URL ..."
    curl -fSL --retry 3 --retry-delay 2 -o "$ARTIFACT.tmp" "$URL"
    mv "$ARTIFACT.tmp" "$ARTIFACT"
elif [ -n "$MODE" ] && [ -f "$MODE" ]; then
    ARTIFACT="$MODE"
else
    echo "Usage: $0 <path-to-artifact.tar.gz> | $0 --pull <release-tag>"
    exit 1
fi

mkdir -p "$APP_DIR" "$BACKUP_DIR" "$LOG_DIR"

# PRoot: ss/netlink và /proc/net/tcp đều bị chặn — dùng bash /dev/tcp builtin
# (exit 0 = connect OK = port busy; connection refused = port free)
port_busy() {
    local p="${1:-}"
    [ -n "$p" ] || return 1
    (exec 3<>"/dev/tcp/127.0.0.1/$p") 2>/dev/null || return 1
    exec 3<&- 3>&- 2>/dev/null
}

echo "=== Deploy FocusProject [$(date '+%Y-%m-%d %H:%M:%S')] ==="
echo "[1/5] Artifact: $ARTIFACT ($(du -h "$ARTIFACT" | cut -f1))"

# --- 1. Backup binary + DB hiện tại ---
if [ -x "$BIN" ]; then
    STAMP=$(date '+%Y%m%d-%H%M%S')
    cp "$BIN" "$BACKUP_DIR/vikunja-$STAMP.bak"
    [ -f "$APP_DIR/vikunja.db" ] && cp "$APP_DIR/vikunja.db" "$BACKUP_DIR/vikunja-db-$STAMP.bak"
    # Giữ tối đa KEEP_BACKUPS bản
    ls -1t "$BACKUP_DIR"/vikunja-*.bak 2>/dev/null | tail -n +"$((KEEP_BACKUPS + 1))" | xargs -r rm -f
    echo "[2/5] Backup saved to $BACKUP_DIR (keep $KEEP_BACKUPS)."
else
    echo "[2/5] No previous binary — first deploy."
fi

# --- 2. Dừng app qua PM2 (chỉ focus-project — KHÔNG đụng SSH/tunnel/app khác) ---
if command -v pm2 >/dev/null 2>&1 && pm2 describe focus-project >/dev/null 2>&1; then
    pm2 stop focus-project >/dev/null
    for _ in $(seq 1 10); do
        port_busy "$APP_PORT" || break
        sleep 1
    done
    echo "[3/5] focus-project stopped via PM2."
elif port_busy "$APP_PORT"; then
    pkill -f "$APP_DIR/vikunja" 2>/dev/null || true
    for _ in $(seq 1 10); do
        port_busy "$APP_PORT" || break
        sleep 1
    done
    echo "[3/5] Vikunja stopped (nohup fallback)."
else
    echo "[3/5] Vikunja was not running."
fi

# --- 3. Giải nén artifact ---
tar -xzf "$ARTIFACT" -C "$APP_DIR"
chmod +x "$BIN"
echo "[4/5] Unpacked: $(ls -lh "$BIN" | awk '{print $5}')"

# --- 4. Khởi động + health check ---
if command -v pm2 >/dev/null 2>&1; then
    if pm2 describe focus-project >/dev/null 2>&1; then
        pm2 restart focus-project --update-env >/dev/null
        echo "[4/5] focus-project restarted via PM2."
    else
        pm2 start "$BIN" --name focus-project --cwd "$APP_DIR" --time >/dev/null
        echo "[4/5] focus-project started via PM2 (new)."
    fi
else
    START_SCRIPT="$HOME/scripts/focus-services.sh"
    if [ -x "$START_SCRIPT" ]; then
        "$START_SCRIPT" start
    else
        cd "$APP_DIR"
        nohup "$BIN" > "$LOG_DIR/focus-project.log" 2>&1 < /dev/null &
        echo $! > "$LOG_DIR/focus-project.pid"
    fi
fi

for _ in $(seq 1 15); do
    if curl -sf -o /dev/null "http://127.0.0.1:$APP_PORT/api/v2/info"; then
        echo "[5/5] Health check OK — http://127.0.0.1:$APP_PORT/api/v2/info"
        echo "=== Deploy SUCCESS ==="
        exit 0
    fi
    sleep 1
done

echo "[5/5] FAILED — app not healthy. Log tail:"
tail -20 "$LOG_DIR/vikunja.log" || true
exit 1
