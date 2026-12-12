# Hướng Dẫn Deploy FocusProject (Vikunja) lên Android VPS

[![Binary: 1 file Go arm64](https://img.shields.io/badge/Build-1%20binary%20arm64-green.svg)](scripts/deploy/android-vps/)
[![DB: SQLite](https://img.shields.io/badge/DB-SQLite%20(file%20duy%20nh%E1%BA%A5t)-blue.svg)]()
[![Tunnel: Cloudflare](https://img.shields.io/badge/Tunnel-Cloudflare%20Zero%20Trust-F38020.svg?logo=cloudflare)](https://www.cloudflare.com/)
[![Mesh VPN: Tailscale](https://img.shields.io/badge/VPN-Tailscale-blue.svg?logo=tailscale)](https://tailscale.com/)

Tài liệu này áp dụng kiến trúc của [termux-ubuntu-vps](https://github.com/manhhuy140805/termux-ubuntu-vps) cho **FocusProject** (Vikunja: Go API + Vue 3 frontend). Điểm khác biệt then chốt so với repo mẫu:

| Repo mẫu (Node.js) | FocusProject (Go) |
|---|---|
| PM2 quản lý app Node | **1 binary `vikunja` duy nhất** — frontend dist được **nhúng sẵn** vào binary qua `go:embed all:dist` (`frontend/files.go`), serve cả API + UI trên **1 cổng 3456** |
| Web server riêng :8080 | Không cần — tunnel trỏ thẳng vào binary |
| PostgreSQL :5432 | **SQLite** — 1 file `vikunja.db`, backup chỉ cần copy |
| `npm install` trên VPS | Build hết trên CI/local, VPS chỉ nhận artifact |

> [!TIP]
> Trên điện thoại **chỉ cần**: binary `vikunja` + `config.yml` + `cloudflared`. Không cần Node, PM2 hay PostgreSQL.

## 1. Mô hình kiến trúc

```text
     [ Người dùng ] → https://app.myserverdemo.net
                           │
                 [ Cloudflare Tunnel ]
                           │
     ┌─────────────────────┴──────────────────────────┐
     │  Ubuntu PRoot trên Android (Tailscale :2222)   │
     │                                                │
     │  • vikunja (1 binary arm64, nhúng FE)          │
     │    ├─ API /api/v2 → :3456                      │
     │    └─ UI (frontend/dist embedded)              │
     │  • SQLite: ~/projects/focus-project/vikunja.db │
     │  • cloudflared (token từ ~/.cloudflared/token) │
     └────────────────────────────────────────────────┘
```

## 2. Thông số mẫu

| Thông số | Giá trị mẫu | Ghi chú |
|---|---|---|
| User Ubuntu PRoot | `deploy` | Theo repo mẫu, sudo không mật khẩu |
| Cổng SSH | `2222` | Qua Tailscale IP `100.x.y.z` |
| Cổng app | `3456` | `service.port` trong `config.yml` |
| Thư mục app | `~/projects/focus-project` | Chứa binary + config.yml + vikunja.db |
| Tunnel | `focus-project` | Public hostname `app.myserverdemo.net` → `localhost:3456` |

## 3. Chuẩn bị VPS (Android)

Các bước Termux → Ubuntu PRoot → user `deploy` → SSH :2222 → Tailscale → cloudflared **giống hệt repo mẫu** — làm theo [README.vi.md của termux-ubuntu-vps](https://github.com/manhhuy140805/termux-ubuntu-vps/blob/main/README.vi.md) đến hết Bước 3 (Cloudflare Tunnel cài sau, ở mục 5). Chỉ cần thêm gói mà Vikunja cần:

```bash
apt install -y curl ca-certificates tzdata
mkdir -p ~/scripts ~/logs ~/projects/focus-project ~/incoming ~/.cloudflared
```

## 4. Deploy lần đầu (thủ công, từ máy tính)

### 4.1. Build artifact arm64

Trên máy tính (đã có Go + pnpm), tại repo FocusProject:

```bash
# 0. (một lần) Cài cross-compiler — mattn/go-sqlite3 cần CGO
sudo apt install -y gcc-aarch64-linux-gnu libc6-dev-arm64-cross

# 1. Build frontend → frontend/dist (sẽ được nhúng vào binary)
cd frontend && pnpm install --frozen-lockfile && pnpm build && cd ..

# 2. Cross-compile arm64 (nhúng dist tự động qua go:embed)
CGO_ENABLED=1 GOOS=linux GOARCH=arm64 CC=aarch64-linux-gnu-gcc \
  go build -trimpath -ldflags "-s -w" -o vikunja .
file vikunja   # phải hiện: ELF 64-bit ... ARM aarch64

# 3. Đóng gói
tar -czf vikunja-arm64.tar.gz vikunja
```

### 4.2. Tạo `config.yml` cho VPS

```bash
cp config-raw.json config.yml 2>/dev/null || true   # hoặc soạn tay theo mẫu dưới
```

Mẫu tối thiểu (file `config.yml` bên VPS, **không commit**):

```yaml
service:
  publicurl: "https://app.myserverdemo.net"
  JWTSecret: "<openssl rand -base64 32>"
  port: 3456
database:
  type: sqlite
  path: "/home/deploy/projects/focus-project/vikunja.db"
mailer:
  enabled: false
```

### 4.3. Tải lên và cài đặt script

```bash
# Từ máy tính, qua Tailscale
scp -P 2222 vikunja-arm64.tar.gz deploy@100.x.y.z:~/incoming/
scp -P 2222 config.yml deploy@100.x.y.z:~/projects/focus-project/
scp -P 2222 scripts/deploy/android-vps/{start-services.sh,deploy.sh} deploy@100.x.y.z:~/scripts/
ssh -p 2222 deploy@100.x.y.z 'chmod +x ~/scripts/*.sh && ~/scripts/deploy.sh ~/incoming/vikunja-arm64.tar.gz'
```

`deploy.sh` tự: backup binary + DB cũ → dừng app → giải nén → khởi động → health check `GET /api/v2/info`. Script `start-services.sh` quản lý SSH + app + tunnel với `start|stop|restart|status`.

## 5. Cloudflare Tunnel

Làm theo mục Tunnel của [repo mẫu](https://github.com/manhhuy140805/termux-ubuntu-vps/blob/main/README.vi.md): tạo tunnel `focus-project` trên Cloudflare Zero Trust, dán token vào `~/.cloudflared/token` (chmod 600), rồi:

```bash
~/scripts/start-services.sh start   # bật SSH + app + tunnel
```

Public hostname: `app.myserverdemo.net` → **HTTP** → `localhost:3456`. Truy cập `https://app.myserverdemo.net` — UI và API cùng 1 origin, không cần cấu hình CORS.

## 6. CI build + deploy từ máy dev

`push main` → CI build frontend + cross-compile arm64 và **publish release `deploy-latest`** (rolling). Việc deploy thực hiện **từ máy dev** — runner cloud → phone qua Tailscale relay không đáng tin khi phone đi mobile data (`dial tcp i/o timeout`), còn máy dev SSH trực tiếp được:

```bash
scripts/deploy/android-vps/deploy-from-dev.sh          # pull release deploy-latest
scripts/deploy/android-vps/deploy-from-dev.sh deploy-latest   # hoặc tag khác
```

(override mục tiêu bằng env `FOCUS_VPS_HOST/PORT/USER/KEY` nếu cần)

Secret cần trên repo: không bắt buộc gì thêm — `permissions: contents: write` cho `GITHUB_TOKEN` để publish release đã cấu hình sẵn trong workflow. (Secrets `SSH_*`/`TAILSCALE_AUTHKEY` cũ có thể xóa nếu không còn dùng.)

## 7. Troubleshooting

| Hiện tượng | Nguyên nhân & xử lý |
|---|---|
| `deploy.sh` báo binary không chạy | Sai kiến trúc — `file vikunja` phải là `ARM aarch64`. Thiếu `CC=aarch64-linux-gnu-gcc` hoặc `CGO_ENABLED=0` gây lỗi `undefined: sqlite3.Error` |
| App chết ngay khi start | Thiếu `config.yml` bên cạnh binary, hoặc `JWTSecret` rỗng — xem `~/logs/vikunja.log` |
| `database is locked` | 2 tiến trình vikunja cùng chạy — `~/scripts/start-services.sh restart` |
| UI ra màn hình trắng sau khi update | Artifact cũ — đảm bảo `pnpm build` chạy **trước** `go build` (embed lấy `frontend/dist` tại lúc build) |
| DNS rebinding chặn tunnel | Cloudflare chỉ proxy các port HTTP chuẩn; app phải ở `localhost:3456`, không đổi port |
| DBeaver xem dữ liệu SQLite | Dùng SSH tunnel qua Tailscale (`100.x.y.z:2222`) rồi mở file `vikunja.db` trực tiếp |

## 8. Checklist vận hành

- [ ] `~/scripts/start-services.sh status` — SSH :2222 ONLINE, Vikunja :3456 ONLINE, Tunnel ONLINE
- [ ] `curl -I http://127.0.0.1:3456/api/v2/info` — `HTTP/1.1 200 OK`
- [ ] `https://app.myserverdemo.net` truy cập được từ mạng ngoài (4G)
- [ ] Backup DB: `cp ~/projects/focus-project/vikunja.db ~/backups/` (deploy.sh tự backup khi mỗi lần deploy)
- [ ] Điện thoại: bật Termux:Boot, tắt tối ưu pin cho Termux (theo repo mẫu, Bước 7)
