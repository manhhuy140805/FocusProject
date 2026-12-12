#!/bin/bash
# ==============================================================================
# Script: focus-services.sh — quản lý RIÊNG app FocusProject (Vikunja) trên
# Android VPS đa dịch vụ. KHÔNG đụng SSH, cloudflared hay các app PM2 khác.
# Location: ~/scripts/focus-services.sh inside Ubuntu PRoot
# Usage: ./focus-services.sh [start|stop|restart|status]
# ==============================================================================
set -u
export PATH="/usr/local/bin:/usr/bin:/bin:$PATH"
export HOME="/home/deploy"

APP_DIR="$HOME/projects/focus-project"
BIN="$APP_DIR/vikunja"
LOG_DIR="$HOME/logs"
PID_FILE="$LOG_DIR/focus-vikunja.pid"
APP_PORT="3456"

mkdir -p "$LOG_DIR" "$APP_DIR"

# PRoot: ss/netlink và /proc/net/tcp đều bị chặn — dùng bash /dev/tcp builtin
# (exit 0 = connect OK = port busy; connection refused = port free)
port_busy() {
    local p="${1:-}"
    [ -n "$p" ] || return 1
    (exec 3<>"/dev/tcp/127.0.0.1/$p") 2>/dev/null || return 1
    exec 3<&- 3>&- 2>/dev/null
}

pid_alive() { [ -f "$PID_FILE" ] && kill -0 "$(cat "$PID_FILE")" 2>/dev/null; }

start_app() {
    if port_busy "$APP_PORT"; then
        echo "[focus-vikunja] port $APP_PORT already in use — is it already running?"
        return 1
    fi
    if [ ! -x "$BIN" ]; then
        echo "[focus-vikunja] ERROR: binary not found at $BIN"
        return 1
    fi
    cd "$APP_DIR" || return 1
    nohup "$BIN" > "$LOG_DIR/focus-vikunja.log" 2>&1 < /dev/null &
    echo $! > "$PID_FILE"
    for _ in $(seq 1 20); do
        if curl -sf -o /dev/null "http://127.0.0.1:$APP_PORT/api/v1/info"; then
            echo "[focus-vikunja] healthy on :$APP_PORT (pid $(cat "$PID_FILE"))"
            return 0
        fi
        sleep 1
    done
    echo "[focus-vikunja] WARN: not healthy after 20s — tail $LOG_DIR/focus-vikunja.log:"
    tail -5 "$LOG_DIR/focus-vikunja.log"
    return 1
}

stop_app() {
    if pid_alive; then
        kill "$(cat "$PID_FILE")" 2>/dev/null
        for _ in $(seq 1 10); do pid_alive || break; sleep 1; done
    fi
    # Fallback: match đúng binary path, không đụng process khác
    pkill -f "^$BIN( |$)" 2>/dev/null
    rm -f "$PID_FILE"
    port_busy "$APP_PORT" && echo "[focus-vikunja] WARN: port $APP_PORT still busy" \
        || echo "[focus-vikunja] stopped."
}

status_app() {
    echo "=== FocusProject (Vikunja) ==="
    echo "Binary:  $(ls -lh "$BIN" 2>/dev/null | awk '{print $5, $9}' || echo 'NOT FOUND')"
    echo "DB:      $(ls -lh "$APP_DIR"/vikunja.db 2>/dev/null | awk '{print $5, $9}' || echo 'NOT FOUND')"
    echo "Port:    $(port_busy "$APP_PORT" && echo "LISTENING :$APP_PORT" || echo 'DOWN')"
    echo "Health:  $(curl -sf -o /dev/null "http://127.0.0.1:$APP_PORT/api/v1/info" && echo OK || echo FAIL)"
    echo "Log:     $(ls -lh "$LOG_DIR/focus-vikunja.log" 2>/dev/null | awk '{print $5, $9}')"
}

case "${1:-start}" in
    start)   start_app ;;
    stop)    stop_app ;;
    restart) stop_app; sleep 2; start_app ;;
    status)  status_app ;;
    *)       start_app ;;
esac
