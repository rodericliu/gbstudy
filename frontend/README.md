# 团队短链服务 — 前端

React + Vite + TypeScript。开发时将 `/api` 代理到后端（默认 `http://127.0.0.1:3001`，可用环境变量 `VITE_API_PROXY_TARGET` 覆盖）。

## 脚本

| 命令 | 说明 |
|------|------|
| `npm run dev` | 开发服务器 |
| `npm run mock-api` | 本地 Mock API（截图与无后端联调） |
| `npm run typecheck` | TypeScript 检查 |
| `npm run build` | 生产构建 |
| `npm run test` | Vitest 单元/组件测试 |

推荐同时开两个终端：`npm run mock-api` 与 `npm run dev`。

## 页面

- `/login`、`/register`：邮箱 + 密码
- `/dashboard`：个人短链（需登录）
- `/admin`：管理端（需 `is_admin`）

未登录访问后台会跳转登录；非管理员访问 `/admin` 会回到 `/dashboard`。最终以 API 401/403 为准。

## API 响应字段假设

> 仓库当前 **无** `feature/backend` 分支；以下与 `src/api/types.ts` 一致，供后端对齐。

### 通用错误

```json
{ "error": "<code>", "message": "<说明>" }
```

前端对 `email_reserved`、`slug_taken`、`slug_reserved`、`invalid_url`、`invalid_slug`、`invalid_expiry` 有专门展示。

### `User`（注册/登录/me）

```ts
{ id: string; email: string; is_admin: boolean }
```

会话：cookie（`credentials: 'include'`）。若后端使用 `role: "admin"` 而非 `is_admin`，需在集成时做一层映射。

### `ShortLink`

```ts
{
  id: string
  original_url: string
  short_path: string   // 如 "/abc12XY"，前端用 location.origin 拼接
  slug: string
  status: "active" | "expired" | "disabled"
  expires_at: string | null  // ISO 8601
  created_at: string
  owner_email?: string       // 管理端列表展示
  click_count?: number
}
```

创建 body（`POST /api/links`）：

```ts
{ original_url: string; slug?: string; expires_at?: string | null }
```

（若后端字段名为 `url`，集成时在 client 层改映射即可。）

### `GET /api/links/{id}/stats`

```ts
{ daily: Array<{ date: string; clicks: number }> }
```

`date` 为 `YYYY-MM-DD`（Asia/Shanghai 日历日）。若不足 30 天，前端用 `normalizeDailyStats` 补 0。

### 列表行为

- `GET /api/links`：仅当前用户、未软删除的短链
- `DELETE /api/links/{id}`：软删除
- 管理端：`GET /api/admin/links`，`POST .../disable`，`POST .../enable`

## Mock 账号（mock-api）

- 普通用户：`user@example.com` / `user1234`
- 管理员：`admin@example.com` / `admin123`
- 注册 `rodericliu@gmail.com` → 409 `email_reserved`