# 团队短链服务（后端）

Go 实现：`net/http` + [chi](https://github.com/go-chi/chi)，Postgres（pgx），Redis 缓存映射，密码 Argon2id。

## 环境变量

| 变量 | 默认 | 说明 |
|------|------|------|
| `HTTP_ADDR` | `:8080` | 监听地址 |
| `DATABASE_URL` | `postgres://shortlink:shortlink@localhost:5432/shortlink?sslmode=disable` | Postgres DSN |
| `REDIS_URL` | `redis://localhost:6379/0` | Redis；不可用时跳过缓存，仍查库校验 |
| `APP_BASE_URL` | `http://localhost:8080` | 同源校验（Origin/Referer）基准 |
| `SESSION_TTL` | `168h` | 会话有效期 |
| `IP_HMAC_KEY` | 开发默认值 | 点击 IP 的 HMAC 密钥；Compose 设置 `REQUIRE_IP_HMAC_KEY=true` 时空值会导致进程退出 |
| `REQUIRE_IP_HMAC_KEY` | （未设置） | 设为 `true`/`1` 时 **必须** 提供非空 `IP_HMAC_KEY`，禁止回退开发默认 |
| `TRUSTED_PROXIES` | `127.0.0.1,::1` | 仅当直连来自这些代理时解析 `X-Forwarded-For` |
| `FRONTEND_DIST` | （空） | Vite 构建目录；设置后由 **Go 同端口** 托管前端（见下） |
| `ADMIN_PASSWORD_FILE` | `.local/admin-bootstrap-password` | 管理员初始明文密码输出路径（勿提交） |

### 同端口托管前端（`FRONTEND_DIST`）

方案：**由 Go 服务提供 `frontend/dist`**（未使用反向代理分流）。

分流规则：

- `/`、`/login`、`/register`、`/dashboard`、`/admin` → `index.html`
- `/assets/*`、`/favicon.svg` 及 dist 根目录下真实存在的文件 → 静态文件
- `/api/*`、`/healthz` → 现有 API
- 其余**单段**路径 → 短链（302 / 404 / 410 提示页，含 `data-reason`）
- 多段未知路径（如 `/dashboard/foo`）→ **404**，不回退 SPA

构建并启动：

```bash
cd frontend && npm ci && npm run build
cd ../backend
export FRONTEND_DIST=../frontend/dist
export APP_BASE_URL=http://localhost:8080
go run ./cmd/server
```

### 前后端分离联调（Vite dev）

- 后端默认：`HTTP_ADDR=:8080`
- Vite 开发服务器代理 `/api` 到后端，默认 `VITE_API_PROXY_TARGET=http://127.0.0.1:3001`

对齐方式（二选一）：

1. **改代理目标**（推荐）：`VITE_API_PROXY_TARGET=http://127.0.0.1:8080 npm run dev`，并设置 `APP_BASE_URL=http://localhost:5173`（或 Vite 实际端口）以使 CSRF 同源校验通过。
2. **改后端端口**：`HTTP_ADDR=:3001 go run ./cmd/server`，保持 Vite 默认代理不变。

## 启动

```bash
# 依赖：Postgres、Redis
sudo service postgresql start
sudo service redis-server start

cd backend
go run ./cmd/server
```

服务启动时自动执行 `migrations/` 嵌入迁移。

## Docker Compose 测试环境

```bash
cp compose.env.example compose.env
# 在 compose.env 中设置 IP_HMAC_KEY（随机字符串，勿提交）
# 测试站若不用 http://localhost:8080 访问，在同一文件设置 APP_BASE_URL（与浏览器地址栏一致）
docker compose up --build
```

访问 `http://localhost:8080`（前端 + API）。`migrate` 服务执行一次 `bootstrap-admin`；初始密码写入宿主机 **`backend/.local/admin-bootstrap-password`**（卷挂载，`.gitignore`），不在日志中输出明文。若该目录曾被容器以 root 创建，首次失败时请 `chown` 为当前用户后重跑 `migrate`。

`compose.env` 缺失或 `IP_HMAC_KEY` 留空时，`app` 因 `REQUIRE_IP_HMAC_KEY=true` **启动失败**，不会使用开发默认密钥。

测试栈仅启动 **一个** `app` 实例；迁移使用 Postgres `pg_advisory_lock` 串行化，避免并发建表冲突。

## 部署 / 测试站配置要点

1. **单独执行一次** `go run ./cmd/bootstrap-admin`（或 Compose 的 `migrate` 服务），再启动 `server`。引导会先校验密码文件路径可写，再写库；若写文件失败会回滚刚写入的哈希。
2. **`APP_BASE_URL`** 必须与浏览器实际访问源完全一致（协议、主机、端口），供 CSRF `Origin`/`Referer` 校验。
3. **测试/Compose 环境** 必须设置独立的 `IP_HMAC_KEY`（随机值，勿入库）；Compose 通过 `REQUIRE_IP_HMAC_KEY=true` 强制非空。测试站的 **`APP_BASE_URL` 写在 `compose.env`**（由 `app` 的 `env_file` 注入；未设置时后端默认 `http://localhost:8080`）。
4. 若 `rodericliu@gmail.com` 已是普通用户，引导 **退出码 1**（不提升权限）。

## 初始管理员（幂等）

```bash
cd backend
go run ./cmd/bootstrap-admin
```

- 创建邮箱 `rodericliu@gmail.com` 的管理员（`is_admin=true`），随机密码的 Argon2id 哈希写入数据库。
- **不会**覆盖已有密码；若该邮箱已是普通用户则退出码 **1**，不提升为管理员。
- 明文密码仅写入 `ADMIN_PASSWORD_FILE`（默认 `backend/.local/admin-bootstrap-password`，已在 `.gitignore`），不写入日志或代码。

## 测试

```bash
createdb -O shortlink shortlink_test   # 必须由测试专用库，勿指向测试站点/生产库
cd backend
go test ./internal/netx/ ./internal/config/ -count=1 -v
go test -tags=integration ./internal/app/ ./internal/cache/ -count=1 -v
```

集成测试会对 `DATABASE_URL` 指向的库执行 **`TRUNCATE`**（用户/短链/点击等表），并对 Redis 测试 DB 执行 **`FlushDB`**。**务必**使用独立测试库（默认 `shortlink_test`）和 Redis DB `1`，**不要**指向 Docker Compose 测试站正在使用的 `shortlink` 库或 Redis DB `0`。

## API 概览

统一错误体：

```json
{ "error": "<code>", "message": "<说明>" }
```

详细字段见 [API.md](./API.md)。

| 方法 | 路径 | 认证 |
|------|------|------|
| POST | `/api/auth/register` | 否 |
| POST | `/api/auth/login` | 否 |
| POST | `/api/auth/logout` | Cookie |
| GET | `/api/auth/me` | Cookie |
| POST | `/api/links` | Cookie |
| GET | `/api/links` | Cookie |
| DELETE | `/api/links/{id}` | Cookie |
| GET | `/api/links/{id}/stats` | Cookie |
| GET | `/api/admin/links` | 管理员 |
| POST | `/api/admin/links/{id}/disable` | 管理员 |
| POST | `/api/admin/links/{id}/enable` | 管理员 |
| GET | `/{slug}` | 否（302 或 HTML 提示） |
| GET | `/healthz` | 否 |

变更类请求需 `Origin` 或 `Referer` 与 `APP_BASE_URL` 同源。会话 Cookie：`session`，HttpOnly，`SameSite=Lax`。