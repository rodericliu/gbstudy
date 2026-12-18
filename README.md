# gbstudy

团队短链服务学习项目。

- **后端**：`feature/backend`（API）
- **前端**：`frontend/`，分支 `feature/frontend`
- **集成基线**：`feature/integration`（前后端 PR 的合并目标，非 `main`）

前端说明见 [frontend/README.md](./frontend/README.md)。
团队短链服务实验仓库。后端实现见 [`backend/README.md`](backend/README.md) 与 [`backend/API.md`](backend/API.md)。

## 测试环境（Docker Compose）

```bash
cp compose.env.example compose.env   # IP_HMAC_KEY 必填；测试站访问源可设 APP_BASE_URL（勿提交）
docker compose up --build
```

详见 `backend/README.md`。
