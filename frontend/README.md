# 团队短链服务 — 前端

React + Vite + TypeScript。开发时将 `/api` 代理到本机 Go 后端（默认 `http://127.0.0.1:8080`，与 `backend` 的 `HTTP_ADDR` 一致）。

联调真实后端时请设置 **`APP_BASE_URL`** 为浏览器地址栏中的页面来源（scheme + host + 端口必须一致），例如开发服务器用 `http://127.0.0.1:5173` 则 `APP_BASE_URL` 也须为 `http://127.0.0.1:5173`（`localhost` 与 `127.0.0.1` 视为不同源）。否则变更类 API 会因 CSRF 同源校验返回 403。生产由 Go 在同一端口提供前端构建产物时，应设 `APP_BASE_URL` 为对外站点 URL。

开发服务器会将符合规则的 **`/{slug}`**（非 `/login`、`/dashboard`、`/admin` 等前端路由与保留字）反代到后端，因此在开发模式下列表里展示的 `http://127.0.0.1:5173/{slug}` 可直接点击跳转；仅 `/api` 走原有代理不足以处理短链。

开发代理目标可用环境变量 **`VITE_API_PROXY_TARGET`** 覆盖，例如：

```bash
VITE_API_PROXY_TARGET=http://127.0.0.1:8080 npm run dev
```

与 Go 后端（默认 `:8080`）联调时，建议：

```bash
VITE_API_PROXY_TARGET=http://127.0.0.1:8080 npm run dev
```

并在后端设置 `APP_BASE_URL` 为 Vite 页面来源（例如 `http://localhost:5173`），以满足 API 同源校验。生产式联调可改为构建前端后由 Go 设置 `FRONTEND_DIST` 单端口提供，见 `backend/README.md`。

## 脚本

| 命令 | 说明 |
|------|------|
| `npm run dev` | 开发服务器 |
| `npm run mock-api` | 本地 Mock API（形状与 `backend/API.md` 一致） |
| `npm run typecheck` | TypeScript 检查 |
| `npm run build` | 生产构建 |
| `npm run test` | Vitest 单元/组件测试 |

推荐同时开两个终端：`npm run mock-api` 与 `npm run dev`。

## 页面

- `/login`、`/register`：邮箱 + 密码
- `/dashboard`：个人短链（需登录）
- `/admin`：管理端（需 `is_admin`）

未登录访问后台会跳转登录；非管理员访问 `/admin` 会回到 `/dashboard`。最终以 API 401/403 为准。

## API 契约（与后端对齐）

权威文档：仓库分支 `cursor/shortlink-backend-12e5` 下 **`backend/API.md`**（`feature/backend` 合并后即以此为准）。

### 通用错误

```json
{ "error": "<code>", "message": "<说明>" }
```

### 认证

`POST /api/auth/register`、`login` 成功体：

```json
{ "email": "user@example.com", "is_admin": false }
```

（无 `id` 字段。）会话为 HttpOnly Cookie，`fetch` 使用 `credentials: 'include'`。

### 短链

创建 `POST /api/links`：

```json
{ "url": "https://…", "slug": "可选", "expires_at": "ISO 可选" }
```

列表 `GET /api/links` / 管理端 `GET /api/admin/links`：

```json
{
  "links": [
    {
      "id": 1,
      "slug": "MyLink",
      "original_url": "https://…",
      "status": "active|expired|disabled",
      "expires_at": null,
      "created_at": "…",
      "updated_at": "…"
    }
  ]
}
```

前端在 `mapLink` 中将 `id` 转为字符串，并用 `` `/${slug}` `` 作为 `short_path` 拼接站点 origin（契约未返回 `short_path`）。

统计 `GET /api/links/{id}/stats`：

```json
{
  "days": [
    { "date": "2026-01-01", "count": 0 }
  ]
}
```

后端已补齐最近 30 个 Asia/Shanghai 自然日；客户端将 `count` 映射为图表用的 `clicks`，并在 mock 等不完整响应时由 `normalizeDailyStats` 补 0。

### 管理端

无 `owner_email` 字段；管理列表展示链接 `id`。禁用/解禁为 `POST /api/admin/links/{id}/disable|enable`。

类型定义：`src/api/types.ts`，映射：`src/api/mappers.ts`。

## Mock 账号（mock-api）

- 普通用户：`user@example.com` / `user1234`
- 管理员：`admin@example.com` / `admin123`
- 注册 `rodericliu@gmail.com` → 409 `email_reserved`