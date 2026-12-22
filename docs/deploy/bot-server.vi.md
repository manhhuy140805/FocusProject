# Bot server cho FocusProject — Quy trình triển khai đầy đủ

Tài liệu này gói toàn bộ quy trình: **cách con bot hoạt động**, **cài đặt theo từng phần**, **điều khiển qua Telegram**, **vận hành always-on**, và **cách triển khai qua USB với agent**. Bot server chạy **trong Ubuntu PRoot (Termux trên Android)** — cùng chỗ với FocusProject deploy theo [android-vps.vi.md](android-vps.vi.md) — nhưng có thể chạy trên VPS Linux thường với cùng quy trình (thay Termux:Boot bằng systemd/cron).

Bộ script đi kèm: [`scripts/bot/`](../../scripts/bot/README.md).

---

## 1. Cách nó hoạt động

### 1.1. Kiến trúc

```text
┌─────────────────────────── Máy chạy bot (Ubuntu PRoot) ─────────────────────┐
│                                                                             │
│  tmux "freepi"  ──  free-pi-cli (TUI, sống lâu, FREEPI_NO_AUTO_UPDATE=1)     │
│                       └─ extension freepi-bridge.ts                         │
│                            ├─ poll ~/.freepi-bot/inbox/*.json mỗi 1s        │
│                            ├─ pi.sendUserMessage(prompt)  → 1 lượt agent    │
│                            ├─ gom message_end → transcript                  │
│                            ├─ agent_settled → outbox + copy transcript      │
│                            └─ gửi command /bot-reset → ctx.newSession()     │
│                                                                             │
│  bot-task.sh      ghi inbox, chờ outbox (CLI)                              │
│  bot-services.sh  start/stop/restart/status tmux freepi                    │
│  telegram-relay.mjs  đọc outbox/error/events/heartbeat → báo Telegram      │
│                      nhận lệnh Telegram → ghi inbox / gọi restart          │
│  (phần 6) adapter  poll task FocusProject → tạo prompt → bot-task.sh       │
└─────────────────────────────────────────────────────────────────────────────┘
        │  HTTPS (model qua FreePi server)        │  HTTPS Telegram Bot API
        ▼                                         ▼
   api.freepi.ai                            api.telegram.org
```

Sau này (phần 6) adapter FocusProject nối vào `bot-task.sh`; bridge + Telegram không phải sửa.

### 1.2. Vì sao phải chạy trong tmux + extension

Đã kiểm chứng trên `free-pi-cli` v0.6.43:

- `parseCliArgs` chỉ nhận cờ của riêng FreePi (`--model`, `--session`, `-c`, `--new`, `--import`, `--device-login`, …). Cờ của pi như `--print`, `--mode json`, `--approve` bị **`unknown argument`** và thoát mã 2.
- `launchPi` luôn dựng `InteractiveMode` (TUI) → **cần TTY**. Trong PRoot không có terminal trực tiếp, nên `tmux` cấp TTY cho nó.
- Điều khiển không cần scrape màn hình nhờ extension API (đối chiếu trong types của `@earendil-works/pi-coding-agent`):
  - `pi.sendUserMessage(text[, {expandPromptTemplates}])` — bơm prompt, luôn mở 1 lượt agent;
  - event `message_end`, `agent_end`, `agent_settled` (Pi dừng hẳn), `session_start` (`reason: startup|new|reload|resume|fork`), `session_compact`, `ui_prompt_start`;
  - `ctx.getContextUsage()` → `{tokens, contextWindow, percent}`;
  - `ctx.sessionManager.getSessionFile()` / `getSessionId()`.
- `/bot-reset` là extension command đăng ký bởi bridge; handler nhận `ExtensionCommandContext` có `ctx.newSession()`. Gọi bằng `pi.sendUserMessage("/bot-reset", {expandPromptTemplates: true})` → pi dispatch command (không gọi model) → tạo session mới **không cần restart tiến trình**.
- Extension nạp từ `<agent-dir>/extensions/` = `~/.free-pi/agent/extensions/` (FreePi truyền `PI_CODING_AGENT_DIR` cho pi).

### 1.3. Vòng đời một task

1. Người dùng (hoặc adapter) ghi `inbox/<name>.json` chứa `{"id":"task-42","prompt":"..."}`.
2. Bridge rename file sang `processing/` (atomic), gọi `pi.sendUserMessage(prompt)`, ghi `state.json` = `busy`.
3. Agent làm việc (đọc/sửa file, chạy lệnh, git, …). Bridge gom từng `message_end` (text assistant, tool calls, tool results) vào bộ nhớ.
4. Khi Pi dừng hẳn (`agent_settled`), bridge ghi:
   - `outbox/<id>.json`: status (`completed`/`aborted`), text cuối, `usage`, `sessionId`, `sessionFile`, đường dẫn transcript;
   - `transcripts/<id>.json` — bản gom (cắt field dài tối đa 4000 ký tự);
   - `transcripts/<id>.session.jsonl` — **copy nguyên vẹn** file session FreePi (đây là transcript đầy đủ, mở lại được bằng `--resume`/`--import`).
5. Bridge tự gửi `/bot-reset` → session mới sạch → `session_start` (reason `new`) → `ready.json` mới, `state.json` = `ready`. Session cũ vẫn nằm nguyên trên đĩa.
6. Người gọi đọc `outbox/<id>.json`. Không bao giờ tái sử dụng context của task trước — mỗi task là một session riêng.

### 1.4. Quyết định thiết kế đã chốt

| Vấn đề | Quyết định |
|---|---|
| Bộ não | FreePi CLI cài trực tiếp trong Ubuntu PRoot, chạy trong tmux |
| Context | **Reset sau mỗi task** (`/bot-reset`), prompt mỗi task phải self-contained |
| Transcript | **Giữ đầy đủ**: bản gom JSON + bản nguyên vẹn session JSONL, theo từng task id |
| Điều khiển | Spool file + CLI (`bot-task.sh`) + Telegram relay riêng; `/remote` của FreePi là kênh phụ |
| Báo "blocked" | Agent kết thúc bằng dòng `BLOCKED: <lý do>`; bridge báo `ui_prompt_start`; relay báo task chạy quá ngưỡng |
| Concurrency | 1 worker, 1 task/lần (máy 2–4 GB RAM PRoot) |
| Tương thích FocusProject | Chưa nối ở phần 1–5; adapter ở phần 6 dùng `veans`/API v2 của bot user |

---

## 2. Yêu cầu & chuẩn bị

### 2.1. Máy chạy bot

| Tài nguyên | Yêu cầu |
|---|---|
| Hệ điều hành | Ubuntu PRoot trong Termux (hoặc Linux thường) |
| RAM | Điện thoại tổng ≥ 3–4 GB khuyến nghị; 2 GB rất chật nếu chạy chung FocusProject + cloudflared. FreePi Node ~250–350 MB RSS khi chạy, ~10 MB cho veans |
| Đĩa | ≥ 500 MB trống cho Node + FreePi + repo + transcript (transcript lớn dần — xem phần 5) |
| Phần mềm | Node ≥ 22.15, `tmux`, `jq`, `git`, `curl` |
| Android | `termux-wake-lock`, tắt tối ưu pin cho Termux, **Termux:Boot** (để tự chạy sau reboot) |
| PRoot | Không có systemd, không `swapon`, không `ss`/netlink → dùng `nohup` + PID file/tmux + `bash /dev/tcp` như các script hiện có |

### 2.2. Thứ tự file và thư mục

```text
~/scripts/
  bot-services.sh          # quản lý phiên FreePi trong tmux
  bot-task.sh              # gửi task + chờ kết quả (CLI)
  telegram-relay.mjs       # daemon Telegram (Node thuần, không npm deps)
  telegram-services.sh     # start/stop/restart/status relay
  bot-watchdog.sh          # (phần 4, sẽ viết) tự restart khi treo/chết
~/.free-pi/agent/extensions/
  freepi-bridge.ts         # extension điều khiển FreePi
  veans-prime.ts           # (khi dùng FocusProject/veans) chèn prompt workflow
~/.freepi-bot/             # spool — xem 3.2
~/.config/freepi-bot/
  telegram.env             # chmod 600: TELEGRAM_BOT_TOKEN, TELEGRAM_CHAT_ID
~/.config/freepi-bot/
  (veans) bot.env          # chmod 600: VEANS_SERVER, VEANS_TOKEN, VEANS_NO_KEYRING
~/logs/
  freepi.log  telegram.log  bridge.log (trong spool)
```

### 2.3. Bảo mật

- Token chỉ nằm trong env file **chmod 600** hoặc `~/.free-pi/agent/credentials.json`; không ghi vào repo, không in ra log/chat.
- Telegram relay chỉ thực thi lệnh cho chat id trong `TELEGRAM_CHAT_ID`; chat lạ chỉ nhận lại chat id của họ.
- Chạy bằng user riêng trong PRoot nếu được; **không để token/DB production trong cùng account** với bot.
- pi/FreePi **không hỏi duyệt từng tool call** → chỉ cho agent làm việc trong repo/thư mục đã định, không để credential nhạy cảm trên máy.
- Trong lúc bridge đang chạy, **không gõ vào TUI** (prompt tay sẽ chen vào task đang chạy). Muốn chat tay: `bot-services.sh stop` trước.

---

## 3. Tham chiếu hệ thống

### 3.1. Script & lệnh

```sh
# 1) Phiên FreePi trong tmux
FREEPI_BOT_WORKDIR=~/work/<repo> ~/scripts/bot-services.sh start   # start|stop|restart|status

# 2) Gửi 1 task và chờ kết quả
~/scripts/bot-task.sh <task-id> <prompt-file|-> [timeout-seconds]
#   exit 0 = completed (in JSON outbox ra stdout)
#   exit 1 = aborted/error/timeout
#   exit 2 = input sai  |  exit 4 = bridge chưa ready

# 3) Telegram
~/scripts/telegram-services.sh start|stop|restart|status

# 4) (phần 4) watchdog
~/scripts/bot-watchdog.sh            # chạy bởi loop/pm2 cron
```

### 3.2. Spool (`FREEPI_BOT_DIR`, mặc định `~/.freepi-bot`)

```text
inbox/<name>.json            script → bridge   {"id":"task-42","prompt":"..."}
                                              {"cmd":"reset"} | {"cmd":"abort"}
processing/                  inbox đã nhận (rename atomic)
outbox/<id>.json             bridge → script   {id,status,text,usage,sessionId,sessionFile,
                                                transcript,nativeTranscript,startedAt,finishedAt}
error/<id>.json              task bị từ chối (JSON lỗi, thiếu field, gửi prompt lỗi)
transcripts/<id>.json        transcript gom (text + tool call/result, cắt 4000 ký tự)
transcripts/<id>.session.jsonl  bản nguyên vẹn file session FreePi
ready.json                   mỗi session_start: {sessionId, sessionFile, at, reason}
state.json                   {phase:"ready"|"busy"|"resetting", id, at}
heartbeat.json               {at, phase, id} — rewrite ~15s khi extension còn sống
events.jsonl                 sự kiện cho relay (vd. ui_prompt_start)
bridge.log                   JSONL mọi sự kiện bridge
telegram-state.json          offset + đã báo gì (relay)
telegram.log                 log relay
telegram.pid                 PID file của relay
```

### 3.3. Biến môi trường

| Biến | Mặc định | Nơi dùng | Ý nghĩa |
|---|---|---|---|
| `FREEPI_BOT_DIR` | `~/.freepi-bot` | tất cả | thư mục spool |
| `FREEPI_BOT_AUTO_RESET` | `1` | bridge | `0` = không tự reset sau task (debug) |
| `FREEPI_BOT_POLL_MS` | `1000` | bridge | chu kỳ poll inbox |
| `FREEPI_BOT_MAX_FIELD` | `4000` | bridge | cắt text/args trong transcript gom |
| `FREEPI_BOT_HEARTBEAT_MS` | `15000` | bridge | chu kỳ ghi heartbeat |
| `FREEPI_BOT_WORKDIR` | `$HOME` | bot-services | cwd của phiên FreePi |
| `FREEPI_BIN` | `free-pi-cli` | bot-services | binary FreePi |
| `FREEPI_SESSION` | `freepi` | bot-services | tên tmux session |
| `FREEPI_NO_AUTO_UPDATE` | `1` (do bot-services set) | FreePi | không tự update giữa chừng |
| `FREEPI_BOT_READY_WAIT` | `60` | bot-task | giây chờ bridge ready |
| `FREEPI_BOT_POLL_INTERVAL` | `2` | bot-task | giây giữa các lần poll outbox |
| `TELEGRAM_BOT_TOKEN` | — | relay | token @BotFather (bắt buộc) |
| `TELEGRAM_CHAT_ID` | — | relay | chat id được phép, cách nhau dấu phẩy |
| `TELEGRAM_STUCK_MINUTES` | `30` | relay | ngưỡng báo task có thể bị block |
| `TELEGRAM_RESET_STUCK_MINUTES` | `5` | relay | ngưỡng báo bridge kẹt resetting |
| `TELEGRAM_POLL_TIMEOUT` | `25` | relay | giây long-poll getUpdates |
| `TELEGRAM_WATCH_MS` | `2000` | relay | chu kỳ quét spool |
| `TELEGRAM_REPORT_TEXT_LIMIT` | `1200` | relay | giới hạn tóm tắt text trong báo cáo |
| `TELEGRAM_QUIET_START` | — | relay | `1` = không gửi tin báo khởi động |
| `TELEGRAM_API_BASE` | `https://api.telegram.org` | relay | override cho test |
| `FREEPI_BOT_SERVICES` | `~/scripts/bot-services.sh` | relay | script cho lệnh `/restart` |

### 3.4. Quy ước prompt cho agent

Mỗi prompt phải **self-contained** (không dựa vào lịch sử task trước) và kết thúc bằng yêu cầu báo cáo:

```text
<Mô tả việc + ngữ cảnh + tiêu chí hoàn thành.>
Kết thúc câu trả lời bằng 1 báo cáo ngắn (≤10 dòng): đã làm gì, file nào, test gì.
Nếu không thể tiếp tục, bắt đầu dòng cuối bằng: BLOCKED: <lý do>.
```

Relay dựa vào `BLOCKED:` để phân loại báo cáo `⛔ bị BLOCKED` khác với `✅ hoàn thành`.

---

## 4. Cài đặt theo từng phần

Mỗi phần kết thúc bằng phép thử chấp nhận được (không sang phần sau khi chưa pass). Thời lượng ước tính trong ngoặc.

### Phần 0 — Chuẩn bị & kiểm tra (0.5 ngày)

```sh
# Trong Ubuntu PRoot (SSH vào như tài liệu android-vps.vi.md)
node -v || echo "need node >= 22.15"
tmux -V || echo "apt-get install -y tmux"
jq --version || echo "apt-get install -y jq"
free -m; df -h ~; nproc
```

Chốt: repo/thư mục agent làm việc (`FREEPI_BOT_WORKDIR`), model FreePi mặc định, cách đăng nhập, ai giữ token, ngân sách allowance/ngày.

**Xong khi:** có thông số máy + danh sách quyết định. Nếu RAM tổng 2 GB và đang chạy chung FocusProject + cloudflared → cân nhắc tách máy hoặc chấp nhận bot chỉ chạy lúc rảnh.

### Phần 1 — Bot core trong PRoot (0.5–1 ngày)

```sh
# Node >= 22.15 (nodesource hoặc nvm)
curl -fsSL https://deb.nodesource.com/setup_22.x | sudo -E bash -
sudo apt-get install -y nodejs git jq tmux
npm install -g free-pi-cli@latest          # cài global, không dùng npx mỗi task

# Đăng nhập không cần browser: in link + code, mở link/ nhập code trên máy khác
free-pi-cli --device-login

# Chạy lần đầu để nhận consent / Secret Shield / chọn model (trong tmux)
tmux new -s freepi-setup
FREEPI_NO_AUTO_UPDATE=1 free-pi-cli --model <model-id>
# /usage xem hạn mức, /model đổi model; Ctrl-b d để detach; tmux kill-session -t freepi-setup

# Cài extension + script
mkdir -p ~/.free-pi/agent/extensions ~/scripts ~/logs
cp scripts/bot/freepi-bridge.ts ~/.free-pi/agent/extensions/
cp scripts/bot/bot-services.sh scripts/bot/bot-task.sh ~/scripts/
chmod +x ~/scripts/*.sh

# Bật bot
FREEPI_BOT_WORKDIR=~/work/<repo> ~/scripts/bot-services.sh start
~/scripts/bot-services.sh status
```

**Nghiệm thu:** `status` báo tmux RUNNING, `ready.json` mới (< 30s), RSS node ~250–350 MB; `heartbeat.json` được rewrite sau 15s; `tmux attach -t freepi` thấy TUI, gõ `/bot-status` có phản hồi.

**Rollback:** `bot-services.sh stop`; xoá `~/.free-pi/agent/extensions/freepi-bridge.ts`.

### Phần 2 — Task, transcript, reset mỗi task (0.5 ngày)

```sh
cat > /tmp/task-test-1.prompt <<'PROMPT'
Trong repo này, hãy liệt kê 3 file Go đầu tiên theo thứ tự tên và cho biết chúng làm gì (1 dòng mỗi file).
Kết thúc câu trả lời bằng 1 báo cáo ngắn ≤10 dòng.
Nếu không thể tiếp tục, bắt đầu dòng cuối bằng: BLOCKED: <lý do>.
PROMPT

~/scripts/bot-task.sh task-test-1 /tmp/task-test-1.prompt 900 > /tmp/task-test-1.json
jq -r '.status, .text, .usage' /tmp/task-test-1.json
ls -la ~/.freepi-bot/transcripts/
cat ~/.freepi-bot/state.json ~/.freepi-bot/ready.json
```

Làm lại task-test-2 để xác nhận session mới (sessionId khác trong `outbox`) và transcript riêng cho từng task. Thử abort: ghi `{"cmd":"abort"}` vào `inbox/` khi task đang chạy (hoặc `/abort` trên Telegram) → outbox `status: aborted`, session reset về ready.

**Nghiệm thu:** 2 task liên tiếp → 2 sessionId khác nhau, `transcripts/<id>.json` + `<id>.session.jsonl` tồn tại cho cả hai, `usage.percent` mỗi task thấp (không tích luỹ), `state.json` về `ready` sau mỗi task.

**Rủi ro & fallback:** nếu `/bot-reset` không chạy trong TUI thật (context vẫn tiếp diễn) → thêm fallback: trước mỗi task gọi `bot-services.sh restart` (chậm hơn vài giây nhưng chắc chắn session mới).

### Phần 3 — Telegram hai chiều (0.5–1 ngày)

1. `@BotFather` → `/newbot` → lấy token.
2. Nhắn bất kỳ cho bot mới → nếu chưa cấu hình chat id, relay trả lời `Chat id của bạn: <id>`.
3. Tạo env file:

```sh
mkdir -p ~/.config/freepi-bot
cat > ~/.config/freepi-bot/telegram.env <<'ENV'
TELEGRAM_BOT_TOKEN=<token từ BotFather>
TELEGRAM_CHAT_ID=<chat id của bạn>
# tuỳ chọn: FREEPI_BOT_DIR=...  FREEPI_BOT_SERVICES=...  TELEGRAM_STUCK_MINUTES=30
ENV
chmod 600 ~/.config/freepi-bot/telegram.env
```

4. Cài và chạy:

```sh
cp scripts/bot/telegram-relay.mjs scripts/bot/telegram-services.sh ~/scripts/
chmod +x ~/scripts/telegram-services.sh
~/scripts/telegram-services.sh start && ~/scripts/telegram-services.sh status
```

**Báo cáo sẽ nhận:** `✅ Task <id> hoàn thành (<thời gian>) · context N%` + tóm tắt; `⛔ Task <id> bị BLOCKED`; `⛔ status=aborted/…`; `⚠️ Task <id> bị từ chối`; `⏸ Agent đang chờ trả lời trên terminal …`; `⏳ Task <id> đã chạy N phút — có thể bị block`; `⚠️ bridge kẹt resetting`.

**Lệnh ra từ Telegram:** nội dung bất kỳ = task mới (`tg-<timestamp>`); `/start` hoặc `/keyboard` = ghim bàn phím
2 nút cố định dưới chat (`☰ Menu`, `📁 Workspace`); `/menu` = menu nút bấm
(Status / Tasks / Workspace / Log / Abort / Reset / Restart); `/ws` hoặc `/workspace [dir]` = chọn thư mục làm việc
bằng nút bấm (ghi `FREEPI_BOT_WORKDIR` vào `~/.config/freepi-bot/bot.env` rồi restart FreePi; từ chối khi bot đang chạy
task); `/help`, `/status` (có workspace), `/tasks`, `/result <id>`, `/abort`, `/reset`, `/restart`, `/log [n]`.
Danh sách workspace = thư mục con của root do `WORKSPACES_ROOT` chỉ định (mặc định `/home/dev`, hỗ trợ
nhiều root cách nhau dấu phẩy; nếu `/home/dev` chưa có thì fallback `~/work` + `~/projects`);
mặc định **không ẩn gì** (đặt env `WORKSPACES_EXCLUDE=a,b` nếu muốn ẩn tên nào đó, vd. khi root là `~/projects`).

**Nghiệm thu:** gửi 1 task từ Telegram → nhận `✅` đúng nội dung; task có `BLOCKED:` → `⛔`; `/abort` dừng được task đang chạy; chat id lạ không thực thi gì.

**Kênh phụ:** trong TUI gõ `/remote` để nối FreePi bot trên Telegram (tin nhắn vào thẳng session, trả lời câu hỏi chặn trên terminal). Chỉ dùng khi bridge không chạy task (prompt tay sẽ chen vào context task).

### Phần 4 — Always-on & tự phục hồi (đã làm)

`bot-watchdog.sh` (one-shot hoặc `loop`) kiểm tra:

- `tmux has-session -t freepi`; `heartbeat.json` không cũ hơn `WATCHDOG_HEARTBEAT_MAX` (180s);
- `state.json` không kẹt `busy` > `WATCHDOG_BUSY_MAX_MIN` (60') hoặc `resetting` > `WATCHDOG_RESET_MAX_MIN` (5');
- khi cần: ghi event `watchdog_restart` vào `events.jsonl` (relay báo Telegram `♻️ Watchdog đã restart FreePi`)
  rồi gọi `bot-services.sh restart`; `flock` chống chạy trùng.

**Chạy watchdog dưới PM2** (đã có trong stack deploy):

```sh
pm2 start ~/scripts/bot-watchdog.sh --name freepi-watchdog --interpreter bash -- loop
pm2 save     # để pm2 resurrect bật lại sau reboot
```

**Env dùng chung** `~/.config/freepi-bot/bot.env` (chmod 600): `FREEPI_BOT_WORKDIR`, `WATCHDOG_INTERVAL`,
`WATCHDOG_HEARTBEAT_MAX`, `WATCHDOG_BUSY_MAX_MIN`, `WATCHDOG_RESET_MAX_MIN` — `bot-services.sh` và
`bot-watchdog.sh` tự source file này.

**Boot:** thêm vào cuối block "Autostart" của `~/scripts/start-services.sh` (được `.bashrc` gọi khi
`proot-distro login ubuntu --user deploy -- /bin/bash` từ Termux:Boot chạy):

```sh
if [ -x "$HOME/scripts/bot-services.sh" ]; then
    "$HOME/scripts/bot-services.sh" start >> "$HOME/logs/bot-boot.log" 2>&1 || true
fi
if [ -x "$HOME/scripts/telegram-services.sh" ] && [ -f "$HOME/.config/freepi-bot/telegram.env" ]; then
    "$HOME/scripts/telegram-services.sh" start >> "$HOME/logs/bot-boot.log" 2>&1 || true
fi
```

Kèm điều kiện Android: `termux-wake-lock`, Termux trong doze whitelist.

**Khởi động thủ công (không cần Termux:Boot):** người dùng mở Termux → chạy `termux-wake-lock` → `proot-distro login ubuntu`
(shell tương tác, không qua SSH). Block autostart trong `~/.bashrc` sẽ chạy `~/scripts/start-services.sh start`
→ sshd, pm2 resurrect, tunnel, rồi 2 hook bot (bot-services + telegram-services) ở cuối `start-services.sh`.
Đã test bằng cách stop sạch bot + relay + `pm2 stop freepi-watchdog` rồi chạy lại đúng 2 dòng hook:
tmux `freepi` lên, `ready.json` mới, relay lên, watchdog online lại.

**Backoff:** trong worker/adapter: nếu 3 task liên tiếp fail hoặc text cuối báo hết allowance → tạm dừng
nhận task (vd. 30'), báo Telegram.

**Nghiệm thu:**
- `tmux kill-session -t freepi && pkill -x free-pi` → watchdog tự restart (đã test trên SO-41B: ~8s
  sau phát hiện `tmux-session-missing`, session mới `ready.json`).
- Reboot điện thoại → bot + relay (và FocusProject nếu cùng máy) tự lên (cần Termux:Boot).
- Task treo giả lập → nhận `⏳ có thể bị block`; `/abort` hoặc watchdog xử lý.

**Rủi ro:** Android vẫn có thể kill Termux khi thiếu RAM → chấp nhận downtime ngắn, task dở coi như fail (caller retry).

### Phần 5 — Hardening & vận hành (0.5 ngày)

- **Log rotation:** `bridge.log`, `telegram.log`, `~/logs/freepi.log` — xoay theo kích thước (vd. `logrotate` nếu có, hoặc cron truncate giữ 7 bản).
- **Transcript/disk:** `transcripts/*.session.jsonl` lớn nhanh theo task → chính sách xoá/chuyển cũ (vd. giữ 30 ngày), theo dõi `df -h`.
- **Backup:** copy `~/.freepi-bot/{outbox,transcripts,state.json}` + `~/.config/` ra chỗ khác định kỳ.
- **Token rotation:** Telegram token (`@BotFather` `/revoke` rồi cập nhật env, restart relay); FreePi sign-in (`free-pi-cli logout` hoặc đăng nhập lại); veans (`veans login`) nếu dùng.
- **Giới hạn:** 1 task/lần, timeout mặc định 30', max retry/giờ; theo dõi RSS node (`ps -o rss,cmd -C node`), cân nhắc `MemoryMax`/pm2 `max_memory_restart`.
- **Chạy thử 24–48h** với vài task thật → không OOM, không kẹt resetting, không rò token vào log.
- **Runbook sự cố:** mục 7 dưới đây.

### Phần 6 — Kết nối FocusProject (1–2 ngày, làm sau)

Mục tiêu: task trong FocusProject tự thành task của bot, kết quả trả lại FocusProject.

**Việc:**

1. **Bot user + token cho FocusProject** (như tài liệu bot users): Settings → Other → Bot Users → Create bot (`bot-<repo>`) → Create token; hoặc dùng `veans init` của repo này (dẫn xuất sẵn bot, share project, mint token, ghi `.veans.yml`, cài hook `veans prime`).
2. **Env cho bot:** tạo `~/.config/freepi-bot/veans.env` (chmod 600):
   ```sh
   VEANS_SERVER=https://<host-focusproject>
   VEANS_TOKEN=tk_...            # token của bot (không phải token của bạn)
   VEANS_NO_KEYRING=1
   ```
   Không có TTY, veans chỉ chấp nhận server khi có `VEANS_SERVER`, token lấy từ `VEANS_TOKEN`.
3. **Extension `veans-prime.ts`** (đặt trong `~/.free-pi/agent/extensions/`): chạy `veans prime` ở `session_start`/`session_compact` và append workflow prompt vào system prompt; im lặng khi không trong repo có `.veans.yml`. (Bản mẫu đã có trên máy phát triển, có thể chép từ đó.)
4. **Adapter** (script riêng, không sửa bridge):
   - Poll task ready từ FocusProject: `veans list --ready` (JSON) hoặc qua API v2; hoặc đọc task theo filter.
   - Chống trùng: chỉ nhận task chưa ai làm; claim trước khi chạy (assignee = bot, bucket In Progress — như `veans claim <id>`), kèm lock `flock`.
   - Tạo prompt self-contained từ mô tả task + acceptance criteria + quy ước `BLOCKED:` + báo cáo ngắn; gọi `bot-task.sh <task-id> <prompt-file>`.
   - Kết quả: cập nhật task `In Review` + comment báo cáo, kèm đường dẫn/tóm tắt transcript (nếu dùng `veans update <id> --status review --comment "..."`).
   - Không tự đóng task `Done`; người review mới đóng (hoặc merge → bucket Done).
   - Không push trực tiếp `main` (CI deploy production chạy theo push main) — bot tạo branch/PR; merge do người.
   - Phối hợp deploy: cùng `flock` chung; không build Go/pnpm nặng trên điện thoại; bot chỉ làm task không cần build nặng hoặc để CI chạy test.
5. **Xoay token FocusProject:** `veans login` hoặc `POST /api/v2/tokens/{id}/rotate`.

**Nghiệm thu:**
- Task tạo trong FocusProject → bot tự nhận, chạy, chuyển `In Review` + comment + transcript; không giẫm task người khác.
- `deploy.sh` chạy trong lúc bot đang chạy → không hỏng task (lock/restart nhịp nhàng).
- Bot không tự push main, không tự mark Done.

### Phần 7 — Mở rộng (chỉ khi cần)

- **Webhook HTTP nhỏ** (loopback) nhận `POST /task` → ghi inbox; expose qua Cloudflare Tunnel nếu cần, có token; dùng cho n8n/CI/app khác.
- **Nhiều repo/project:** mỗi repo một workspace; vẫn 1 FreePi session để tiết kiệm RAM (hoặc restart khi đổi repo).
- **Nhiều worker:** chỉ khi có máy/VPS riêng đủ RAM; PRoot 2–4 GB chỉ 1 worker.
- **Tóm tắt hàng ngày:** cron gửi digest (số task, lỗi, dung lượng) lên Telegram thay vì heartbeat liên tục.

---

## 5. Triển khai qua USB với agent

Nếu bạn cắm điện thoại vào máy tính qua USB và giao agent thực thi, cách làm như sau (agent đã kiểm tra sẵn `adb`, `ssh`, `scp` trên máy phát triển).

### 5.1. Chuẩn bị phía bạn (bắt buộc, thao tác tay)

1. Điện thoại: bật **Developer options** → **USB debugging**.
2. Cắm USB, mở khóa máy, bấm **Allow USB debugging** khi hộp thoại RSA hiện trên điện thoại.
3. Trong Ubuntu PRoot: đảm bảo `sshd` đang chạy (như `start-services.sh`) — đây là đường vào chính. Nếu chưa có, bật `allow-external-apps=true` trong `~/.termux/termux.properties` để dùng `RUN_COMMAND` intent hoặc chuẩn bị `adb shell` + chạm màn hình.
4. Cài **Termux:Boot**; tắt tối ưu pin cho Termux (hoặc cho phép agent tap qua adb).

### 5.2. Đường vào máy (ưu tiên → phụ)

```sh
adb devices                             # phải thấy device
adb forward tcp:2222 tcp:2222           # chuyển SSH port 2222 của máy ra localhost
ssh -p 2222 deploy@127.0.0.1            # vào thẳng Ubuntu PRoot
```

Nếu chưa bật sshd: dùng Tailscale IP (như tài liệu android-vps) khi có mạng, hoặc `adb shell` + Termux `RUN_COMMAND` intent, hoặc `adb shell input`/tool `mobile_device` cho các bước cần chạm màn hình (screenshot, ui_tree, tap, type).

### 5.3. Phân chia công việc

**Agent tự làm được:** kiểm tra máy (P0); cài Node/tmux/jq/`free-pi-cli`; copy extension + script; bật/tắt dịch vụ; chạy test P1–P2; cấu hình Telegram từ token bạn đưa; viết + cài watchdog P4; hardening P5; test kill/restart; đọc log, báo kết quả.

**Bạn phải làm / cung cấp:**
- Bấm **Allow USB debugging**; quyền UI trên máy (Termux:Boot, tối ưu pin) — hoặc uỷ quyền rõ ràng để agent tap qua adb.
- **FreePi:** khi agent chạy `free-pi-cli --device-login`, bạn mở link + nhập code (trên máy khác/điện thoại); xác nhận consent / Secret Shield / chọn model.
- **Telegram:** token @BotFather + chat id (ghi vào env file 600 hoặc đưa agent ghi giúp, không echo); nhắn 1 tin cho bot để test.
- **Quyết định:** repo/thư mục làm việc, model, có cho bot `git commit/push` không.
- **Phần 6:** URL FocusProject + token/đăng nhập (agent ghi vào env 600).

**Agent không làm:** nhập hộ credential/consent thay bạn (trừ khi bạn yêu cầu rõ), sửa/chạy gì vào production mà chưa hỏi, lưu token vào repo/Agent Drive.

### 5.4. Quy trình checkpoint

1. Bạn cắm USB → agent `adb devices`, kiểm tra đường vào PRoot → báo kết quả **trước khi sửa gì**.
2. P0: agent báo thông số máy (RAM, đĩa, phiên bản) → bạn duyệt.
3. P1: agent cài đặt, bật bot; đến device-login thì dừng đưa link/code cho bạn.
4. P2: agent chạy 2–3 task test, gửi kết quả outbox/transcript (không token).
5. P3: bạn đưa token Telegram → agent cấu hình, test 2 chiều.
6. P4–P5: agent viết watchdog/boot, test kill/reboot (bạn bật Termux:Boot), giao runbook.
7. P6 (khi bạn muốn): adapter FocusProject.

---

## 6. Vận hành hằng ngày (cheat sheet)

```sh
# Trạng thái
~/scripts/bot-services.sh status
cat ~/.freepi-bot/state.json ~/.freepi-bot/ready.json ~/.freepi-bot/heartbeat.json
~/scripts/telegram-services.sh status

# Gửi task từ CLI
~/scripts/bot-task.sh task-$(date +%Y%m%d-%H%M%S) /tmp/prompt.txt 1800

# Xem transcript
jq -r '.text' ~/.freepi-bot/outbox/<id>.json
less ~/.freepi-bot/transcripts/<id>.json

# Vào TUI (nhớ: đừng gõ khi bridge đang chạy task)
tmux attach -t freepi        # Ctrl-b d để detach

# Dừng/khởi động lại
~/scripts/bot-services.sh stop|start|restart
~/scripts/telegram-services.sh stop|start|restart
```

Chat Telegram: xem mục 4 Phần 3.

---

## 7. Runbook sự cố

| Hiện tượng | Nguyên nhân & xử lý |
|---|---|
| `bot-task.sh` exit 4 `bridge not ready` | FreePi chưa chạy / extension chưa có / còn kẹt resetting. `bot-services.sh status`, attach tmux xem, `restart` |
| Task kẹt `busy` mãi | Agent treo hoặc chờ gì đó. Gửi `{"cmd":"abort"}` vào `inbox/` (hoặc `/abort`), không được thì `bot-services.sh restart` |
| `state.json` kẹt `resetting` | `/bot-reset` không hoàn tất. `bot-services.sh restart`; thử `{"cmd":"reset"}` lại |
| Không có `ready.json` / `heartbeat` cũ | Extension bị lỗi hoặc FreePi chết. Xem `tmux attach`, `~/.freepi-bot/bridge.log`, `~/logs/freepi.log` |
| Telegram không báo gì | `telegram-services.sh status`; xem `telegram.log`; kiểm tra env token/chat id; relay phải chạy cùng `FREEPI_BOT_DIR` với bridge |
| Hết allowance FreePi | TUI/relay báo thiếu; chờ kỳ mới hoặc mua credits (`/buy-credits`); worker cần backoff, không retry dồn |
| Android kill Termux | Bot dừng; kiểm tra Termux:Boot + `termux-wake-lock` + tối ưu pin; `bot-services.sh start` lại |
| `database is locked` (FocusProject) | 2 tiến trình vikunja cùng chạy — `~/scripts/start-services.sh status`, không đụng khi bot đang chạy nếu chung máy |
| Transcript quá lớn | Xoá/move transcript cũ; giảm `TELEGRAM_REPORT_TEXT_LIMIT`/`FREEPI_BOT_MAX_FIELD` nếu cần |

---

## 8. Trạng thái kiểm chứng

| Hạng mục | Trạng thái |
|---|---|
| `freepi-bridge.ts` state machine (session_start → task → message_end → agent_settled → outbox/transcript → reset → session mới; error/invalid; abort; ui_prompt_start; heartbeat) | Đã test harness Node với `pi` giả |
| `bot-task.sh` (chờ ready → ghi inbox → chờ outbox → exit code) | Đã test end-to-end với bridge giả |
| `telegram-relay.mjs` (lệnh vào, báo ra, allowlist, stuck alert, BLOCKED) | Đã test với Telegram API giả (HTTP local) |
| `bash -n` / `node --check` cho các script | Pass |
| `veans` (build trong `veans/`, `init --help` OK) | Đã build trên máy phát triển; chưa dùng với server thật |
| Chạy FreePi TUI thật trong tmux + `/bot-reset` → `ctx.newSession()` | **Đã test thật** trên SO-41B (3 task test: session mới mỗi task, `reason: new` trong ~2s) |
| `bot-services.sh start` (cần tmux) | **Đã test thật** trên Ubuntu PRoot |
| Telegram API thật (BotFather token) | **Đã test thật**: báo cáo ✅ tới chat, lệnh `/status` OK, gửi task `tg-…` từ Telegram → outbox `completed` |
| Chạy trên Ubuntu PRoot / Android thật | **Đã test thật** (Sony SO-41B, Android 11, Ubuntu 26.04 PRoot) |
| Watchdog P4 | **Đã viết + test thật**: PM2 `freepi-watchdog`, kill tmux → tự restart ~8s; `pm2 save` |
| Adapter FocusProject P6 | **Chưa viết** (theo kế hoạch) |
| Autostart khi mở Ubuntu thủ công | **Đã test hook**: stop bot+relay+watchdog → chạy lại hook của `start-services.sh` → mọi thứ lên lại; còn `.bashrc` → `start-services.sh` là cơ chế sẵn có của máy. Termux:Boot bỏ qua theo quyết định người dùng |

**Ghi chú từ lần triển khai thật:** FreePi hiện tên tiến trình `free-pi` (không phải `node`);
máy chỉ cho 1 session/account nên `bot-services.sh stop/restart` phải `pkill -x free-pi`; PRoot trả
DNS IPv6 trước (IPv6 không ra ngoài) → `telegram-relay.mjs` đặt `setDefaultResultOrder("ipv4first")`
và retry 3 lần; FreePi TUI thỉnh thoảng hiện popup nội bộ (khảo sát/gợi ý Agent Drive) — bridge chỉ
ghi `ui_prompt_start`, không chặn task; RAM thực: free-pi ~155–185 MB, node relay ~40 MB.

---

## 9. Checklist nhanh

- [x] P0: Node ≥ 22.15, tmux, jq, git, RAM/đĩa được kiểm tra
- [x] P1: free-pi-cli đăng nhập (Google connect link), consent xong, extension cài, `ready.json` mới
- [x] P2: 2 task test liên tiếp, khác sessionId, transcript đầy đủ cả 2 dạng, abort OK
- [x] P3: telegram.env (600), relay chạy, task từ Telegram → báo `✅`, `/status` OK
- [x] P4: watchdog chạy (kill tmux → tự restart ~8s); boot hooks đã test (không dùng Termux:Boot — mở Termux thủ công,
  `proot-distro login ubuntu` → `.bashrc` → `start-services.sh` khởi động bot + relay)
- [ ] P5: log rotation, backup transcript, token rotation, chạy thử 24–48h
- [ ] P6 (khi làm): adapter FocusProject + veans env + không push main + không tự Done
