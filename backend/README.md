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
| `IP_HMAC_KEY` | 开发默认值 | 点击 IP 的 HMAC 密钥 |
| `TRUSTED_PROXIES` | `127.0.0.1,::1` | 仅信任代理才解析 `X-Forwarded-For` |
| `ADMIN_PASSWORD_FILE` | `.local/admin-bootstrap-password` | 管理员初始明文密码输出路径（勿提交） |

## 启动

```bash
# 依赖：Postgres、Redis
sudo service postgresql start
sudo service redis-server start

cd backend
go run ./cmd/server
```

服务启动时自动执行 `migrations/` 嵌入迁移。

## 初始管理员（幂等）

```bash
cd backend
go run ./cmd/bootstrap-admin
```

- 创建邮箱 `rodericliu@gmail.com` 的管理员（`is_admin=true`），随机密码的 Argon2id 哈希写入数据库。
- **不会**覆盖已有密码；若该邮箱已是普通用户则**不提升**为管理员。
- 明文密码仅写入 `ADMIN_PASSWORD_FILE`（默认 `backend/.local/`，已在 `.gitignore`），不写入日志或代码。

## 测试

```bash
createdb -O shortlink shortlink_test   # 或由 postgres 用户创建
cd backend
go test -tags=integration ./internal/app/ -count=1 -v
```

测试使用 `DATABASE_URL`（默认 `shortlink_test`）与 Redis DB `1`。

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