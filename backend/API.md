# HTTP API

## 认证

### POST `/api/auth/register`

请求：

```json
{ "email": "user@example.com", "password": "your-password" }
```

- 邮箱规范化（去空白、小写）后唯一；不可注册 `rodericliu@gmail.com`（含大小写变体）→ `409` `email_reserved`。
- 不可设置 `is_admin`。

成功 `201`：

```json
{ "email": "user@example.com", "is_admin": false }
```

并设置会话 Cookie。

### POST `/api/auth/login`

请求同注册字段。失败统一 `401` `unauthorized`（不区分邮箱/密码）。成功 `200` 同 `/me` 字段并设置 Cookie。

### POST `/api/auth/logout`

`204`，清除 Cookie 并吊销会话。

### GET `/api/auth/me`

成功 `200`：

```json
{ "email": "user@example.com", "is_admin": false }
```

未登录 `401`。

---

## 短链（需登录）

### POST `/api/links`

```json
{
  "url": "https://example.com/page",
  "slug": "optionalCustom",
  "expires_at": "2026-12-31T23:59:59Z"
}
```

- `url` 必填，仅 `http`/`https`。
- `expires_at` 可选，若提供须为未来时间。
- `slug` 可选：4–32 位 `^[A-Za-z0-9_-]+$`，区分大小写；小写命中保留字 → `400` `slug_reserved`；冲突 → `409` `slug_taken`。省略则自动 7 位 `[A-Za-z0-9]`。

成功 `201`：

```json
{
  "id": 1,
  "slug": "MyLink",
  "original_url": "https://example.com/page",
  "status": "active",
  "expires_at": null,
  "created_at": "2026-01-01T00:00:00Z",
  "updated_at": "2026-01-01T00:00:00Z"
}
```

`status`：`active` | `disabled` | `expired`（列表不含已删除项）。

### GET `/api/links`

```json
{ "links": [ /* 同上对象数组，仅当前用户未删除 */ ] }
```

### DELETE `/api/links/{id}`

所有者软删除；`204`。非本人或不存在 `404`。

### GET `/api/links/{id}/stats`

```json
{
  "days": [
    { "date": "2026-01-01", "count": 0 }
  ]
}
```

最近 30 个自然日（含今天），时区 `Asia/Shanghai`，无点击补 0。非本人 `404`。

---

## 管理端（管理员 Cookie）

### GET `/api/admin/links`

同列表结构，包含已禁用、未删除链接。

### POST `/api/admin/links/{id}/disable`

`200` 返回当前链接对象；已删除 `404`。重复禁用仍 `200`。

### POST `/api/admin/links/{id}/enable`

清空 `disabled_at`；已删除 `404`。若已过期，`status` 仍为 `expired`。

非管理员 `403`。

---

## 跳转

### GET `/{slug}`

判定顺序：不存在/已删除 → 已禁用 → 已过期 → 有效。

| 情况 | HTTP | HTML `data-reason` |
|------|------|-------------------|
| 不存在或已删除 | 404 | `not_found` |
| 已禁用 | 410 | `disabled` |
| 已过期 | 410 | `expired` |
| 有效 | 302 | — |

无效访问不计点击；有效时写点击（失败仍 302）。

### GET `/healthz`

`200` 正文 `ok`。