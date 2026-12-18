# 前端 × 真实 Go 后端联调记录

**分支：** `fix/frontend-integration`（基于 `main` @ 5caa402）  
**环境：** Postgres 16、Redis、`backend` `:8080`，Vite dev `http://127.0.0.1:5173`  
**日期：** 2026-12-18  

## 端口与代理

| 项 | 结论 |
|----|------|
| `frontend/vite.config.ts` 默认代理目标 | 已由 `http://127.0.0.1:3001` 改为 **`http://127.0.0.1:8080`**（与 `HTTP_ADDR` 默认一致） |
| `VITE_API_PROXY_TARGET` | 可覆盖；说明已写入 `frontend/README.md` |
| `APP_BASE_URL` | 必须与浏览器地址栏 **完全一致**（含 `localhost` vs `127.0.0.1`）。开发联调使用 `APP_BASE_URL=http://127.0.0.1:5173` |

## CSRF / Cookie / 代理

- 浏览器经 Vite 代理访问 `/api` 时，`Origin: http://127.0.0.1:5173`；后端 `SameOrigin` 校验通过（在 `APP_BASE_URL` 匹配前提下）。
- 无 `Origin` 的 `POST /api/links` → **403** `csrf` / `来源校验失败`（见 `integration-api-check.log`）。
- 会话 Cookie `session`（HttpOnly, SameSite=Lax）在代理场景下注册/登录后 `GET /api/auth/me` 正常。

## API 联调结果（真实响应，摘自 `artifacts/integration-api-check.log`）

| 场景 | HTTP | error / 表现 |
|------|------|----------------|
| 注册普通用户 | 201 | `email`, `is_admin:false` |
| 注册 `rodericliu@gmail.com` | 409 | `email_reserved` / 该邮箱不可注册 |
| 登录 | 200 | 用户体 + Set-Cookie |
| `GET /api/auth/me`（已登录） | 200 | 当前用户 |
| 创建自定义 slug | 201 | 返回 `id`、`slug` 等 |
| slug 重复 | 409 | `slug_taken` |
| slug `admin` | 400 | `slug_reserved` |
| URL `not-a-url` | 400 | `invalid_url` |
| slug `ab`（过短） | 400 | `invalid_slug` |
| `expires_at` 过去 | 400 | `invalid_expiry` |
| `GET /api/links` | 200 | `{ links: [...] }` |
| 访问 `/{slug}` 产生点击 | 302 → 目标站 | 统计当日 `count:1`（Asia/Shanghai 30 天序列，其余日为 0） |
| `DELETE /api/links/{id}` | 204 | — |
| 未登录 `GET /api/links` | 401 | `unauthorized` |
| 普通用户 `GET /api/admin/links` | 403 | `forbidden` |
| 管理员 `GET /api/admin/links` | 200 | 全站列表 |
| 管理员禁用 / 解禁 | 200 | `status: disabled` → `active` |

## 浏览器 UI（Vite + 真实后端）

| 场景 | 观察 |
|------|------|
| 登录 / 注册页 | 正常渲染（截图 `01-login`、`02-register`） |
| 保留邮箱注册 | 页面 `role=alert` 展示错误与 `email_reserved` 说明（`03-register-email-reserved`） |
| 注册 → 个人后台 | 列表、创建短链、图表（`04-dashboard`、`05-dashboard-stats-chart`） |
| 未登录访问 `/dashboard` | 重定向 `/login`（`07-dashboard-guard-login`） |
| 非管理员访问 `/admin` | 重定向 `/dashboard`（脚本验证 URL） |
| 管理员 `/admin` | 列表与禁用操作（`06-admin`、`08-admin-disabled`） |
| 创建失败文案 | 前端 `DashboardPage` 对 `slug_taken`、`slug_reserved`、`invalid_*` 有错误码提示；本次 API 侧已全部验证，未再逐条截图失败表单 |

## 同端口提供前端构建产物

**main 上 Go 后端尚未挂载 `dist` 静态资源**（`router.go` 仅有 `/api`、`/healthz`、`/{slug}`）。

使用 `frontend/scripts/serve-same-port.mjs` 模拟目标拓扑：

- `http://127.0.0.1:9080` 提供 `dist` + SPA 回退（`/login`、`/register`、`/dashboard`、`/admin`）
- `/api/*` 反代到 `:8080`
- 符合 slug 规则的 `/{slug}` 反代到后端（短链跳转）
- `APP_BASE_URL=http://127.0.0.1:9080` 时登录与后台正常（`09-prod-same-port-login`、`10-prod-same-port-dashboard`）

**Vite 生产构建：** 未设置 `base`，资源为 `/assets/...`，与上述网关一致。前端路由与后端保留 slug（`login`、`admin`、`dashboard` 等）无冲突。

## 未改后端 / 遗留项

- 后端未实现内嵌静态文件；生产需后续在 Go 侧接入或前置网关。
- `APP_BASE_URL` 仅支持单一 origin，开发时须与 Vite 访问 host 对齐（运维/文档层面，非前端 defect）。

## 测试命令

```bash
cd frontend && npm run typecheck && npm run test && npm run build
```

结果：typecheck 通过；Vitest **12** 用例通过；build 成功。

## 截图路径

`artifacts/screenshots/integration/`：

- `01-login.png` … `10-prod-same-port-dashboard.png`（不含管理员明文密码）