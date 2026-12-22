#!/bin/bash
# ==============================================================================
# Script: start-services.sh — FocusProject (Vikunja) trên Android VPS
# Location: ~/scripts/start-services.sh inside Ubuntu PRoot
# Usage: ./start-services.sh [start|stop|restart|status]
# Tham khảo kiến trúc: https://github.com/manhhuy140805/termux-ubuntu-vps
# ==============================================================================

export PATH="/usr/local/bin:/usr/bin:/bin:$PATH"
export HOME="/home/deploy"

APP_DIR="$HOME/projects/focus-project"
BIN="$APP_DIR/vikunja"
LOG_DIR="$HOME/logs"
PID_FILE="$LOG_DIR/vikunja.pid"
SSH_PORT="2222"
APP_PORT="3456"

mkdir -p "$LOG_DIR"

start_ssh() {
    sudo mkdir -p /run/sshd
    sudo chmod 0755 /run/sshd
    if ! ss -lnt | grep -q ":$SSH_PORT "; then
        sudo service ssh start
        echo "[SSH] OpenSSH server started on port $SSH_PORT."
    else
        echo "[SSH] SSH server is already running."
    fi
}

start_app() {
    if ss -lnt | grep -q ":$APP_PORT "; then
        echo "[Vikunja] already running on port $APP_PORT."
        return
    fi
    if [ ! -x "$BIN" ]; then
        echo "[Vikunja] ERROR: binary not found at $BIN"
        return
    fi
    cd "$APP_DIR" || return
    nohup "$BIN" > "$LOG_DIR/vikunja.log" 2>&1 < /dev/null &
    echo $! > "$PID_FILE"
    # Chờ health check tối đa 15 giây
    for _ in $(seq 1 15); do
        if curl -sf -o /dev/null "http://127.0.0.1:$APP_PORT/api/v2/info"; then
            echo "[Vikunja] started on port $APP_PORT (pid $(cat "$PID_FILE"))."
            return
        fi
        sleep 1
    done
    echo "[Vikunja] WARN: did not become healthy within 15s — check $LOG_DIR/vikunja.log"
}

start_tunnel() {
    if pidof cloudflared > /dev/null 2>&1; then
        echo "[Cloudflare] cloudflared is already running."
        return
    fi
    TOKEN_FILE="$HOME/.cloudflared/token"
    if [ -f "$TOKEN_FILE" ]; then
        TOKEN=$(tr -d '\n\r' < "$TOKEN_FILE")
        echo "[Cloudflare] Starting tunnel with token from $TOKEN_FILE..."
        nohup cloudflared tunnel run --token "$TOKEN" \
            > "$LOG_DIR/cloudflared.log" 2>&1 < /dev/null &
        echo "[Cloudflare] Started with PID $!"
    else
        echo "[Cloudflare] WARN: token file not found at $TOKEN_FILE"
    fi
}

start_bot() {
    # Optional FreePi bot worker (see docs/deploy/bot-server.vi.md).
    if [ -x "$HOME/scripts/bot-services.sh" ]; then
        "$HOME/scripts/bot-services.sh" start >> "$LOG_DIR/bot-boot.log" 2>&1 || true
        echo "[Bot] bot-services started (or already running)."
    fi
    if [ -x "$HOME/scripts/telegram-services.sh" ] && [ -f "$HOME/.config/freepi-bot/telegram.env" ]; then
        "$HOME/scripts/telegram-services.sh" start >> "$LOG_DIR/bot-boot.log" 2>&1 || true
        echo "[Bot] telegram relay started (or already running)."
    fi
}

start_services() {
    echo "=== Starting Services [$(date '+%Y-%m-%d %H:%M:%S')] ==="
    start_ssh
    start_app
    start_tunnel
    start_bot
}

stop_services() {
    echo "=== Stopping Services ==="
    if [ -f "$PID_FILE" ]; then
        kill "$(cat "$PID_FILE")" 2>/dev/null && echo "[Vikunja] Stopped."
        rm -f "$PID_FILE"
    fi
    pkill -f "$BIN" 2>/dev/null && echo "[Vikunja] Stopped (pkill)."
    sudo service ssh stop > /dev/null 2>&1 && echo "[SSH] Stopped."
    killall cloudflared 2>/dev/null || pkill -9 cloudflared 2>/dev/null
    echo "[Cloudflare] Stopped."
}

status_services() {
    echo "=== Android VPS Service Health Check ==="
    echo "SSH (:2222):        $(ss -lnt | grep -q ":$SSH_PORT " && echo 'ONLINE' || echo 'OFFLINE')"
    echo "Vikunja (:3456):    $(curl -sf -o /dev/null "http://127.0.0.1:$APP_PORT/api/v2/info" && echo 'ONLINE' || echo 'OFFLINE')"
    echo "Tunnel:             $(pidof cloudflared > /dev/null 2>&1 && echo 'ONLINE' || echo 'OFFLINE')"
    echo "DB file:            $(ls -lh "$APP_DIR"/vikunja.db 2>/dev/null | awk '{print $5, $9}' || echo 'NOT FOUND')"
    echo "Binary:             $(ls -lh "$BIN" 2>/dev/null | awk '{print $5, $9}' || echo 'NOT FOUND')"
}

case "$1" in
    start)   start_services ;;
    stop)    stop_services ;;
    restart) stop_services; sleep 2; start_services ;;
    status)  status_services ;;
    app)     start_app ;;
    *)       start_services ;;
esac
