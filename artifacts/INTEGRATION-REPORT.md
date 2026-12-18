# 前端 × 真实 Go 后端联调记录（修订）

**分支：** `fix/frontend-integration`  
**环境：** Postgres 16、Redis、Go `:8080`，Vite `http://127.0.0.1:5173`  
**日期：** 2026-12-18  

## 1. 点击统计图

**原因：** 截图脚本在 `useEffect` 拉取统计之后才用 `page.request` 打短链，且选中行未变化时不会重新请求；柱子高度为 0 时在 Recharts 中不可见。

**处理：**

- 前端：再次点击已选中的列表行会 **重新拉取统计**（`DashboardPage` `loadStatsFor`）。
- 截图：创建 slug 后通过 **开发入口 URL**（`http://127.0.0.1:5173/{slug}`）连续请求 3 次（`maxRedirects: 0`），再双击列表行并等待柱形 `height > 2`。

**结果：** `05-dashboard-stats-chart.png` 在 **12-18（Asia/Shanghai）** 可见蓝色柱子（约 3 次点击）；`04-dashboard.png` 同步。

## 2. 管理端禁用截图

**原因：** 脚本等待按钮文案 `解禁`，实际 UI 为 **`解除禁用`**；禁用未等待 API 完成即截图。

**处理：** 点击「禁用」后等待 `/disable` 响应与 `.badge-disabled` /「解除禁用」按钮；截图 `08-admin-disabled.png`。再点「解除禁用」，等待「有效」，截图 `11-admin-reenabled.png`。

## 3. 短链跳转状态码（`integration-api-check.log` 第 12 步）

使用 `--max-redirs 0`，记录短链自身响应（不跟随目标站）：

```
HTTP/1.1 302 Found
Location: https://example.com/target
shortlink_status=302 location=https://example.com/target
```

（此前 `curl -L` 后的 404 来自 `example.com`，已修正脚本与 slug 每次运行唯一化。）

## 4. 开发模式短链地址

**验证：** `http://127.0.0.1:5173/uiLink…` 经 Vite 中间件反代后端 → **302** `Location: https://example.com/integration-target`（截图脚本控制台输出）。

**改动：** `vite.config.ts` 增加 `dev-short-link-proxy` 插件：仅将符合 `^[A-Za-z0-9_-]{4,32}$` 且非保留字、非 `/login` 等 SPA 路径的请求转到 `VITE_API_PROXY_TARGET`；`/api` 仍走原有代理。

## 5. 同端口模拟（`serve-same-port.mjs` @ 9080）

| 检查项 | 结果 |
|--------|------|
| 普通用户登录、列表有短链 | `10-prod-same-port-dashboard.png` |
| 硬刷新 `/dashboard` | 正常 SPA |
| 非管理员访问 `/admin` | 重定向 `/dashboard` |
| `/{slug}` | **302** 到目标 URL（不经 SPA） |

`APP_BASE_URL=http://127.0.0.1:9080` 联调同端口登录/写操作。

## 端口 / 代理（摘要）

- 默认 API 代理：`http://127.0.0.1:8080`
- `APP_BASE_URL` 必须与浏览器 origin 完全一致（含 `127.0.0.1` vs `localhost`）

## artifacts 安全

已检索 `artifacts/`，**无**管理员明文密码或 bootstrap 文件内容。

## 截图路径

`artifacts/screenshots/integration/`：`01`–`11`（含 `08-admin-disabled`、`11-admin-reenabled`、`10-prod-same-port-dashboard` 普通用户有数据）。

## 测试

```bash
cd frontend && npm run typecheck && npm run test && npm run build
```

通过。

## 复现截图 / 日志

```bash
# API 日志（后端 APP_BASE_URL=http://127.0.0.1:5173）
INTEGRATION_ORIGIN=http://127.0.0.1:5173 frontend/scripts/integration-api-check.sh

# 截图（自动切换 5173 / 9080 后端）
frontend/scripts/run-integration-capture.sh
```