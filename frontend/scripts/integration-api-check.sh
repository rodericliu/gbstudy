#!/usr/bin/env bash
# 真实后端 API 联调记录（非 mock）。需 backend :8080 与 APP_BASE_URL 一致。
set -euo pipefail
ORIGIN="${INTEGRATION_ORIGIN:-http://127.0.0.1:5173}"
API="${INTEGRATION_API:-http://127.0.0.1:8080}"
ORIGIN_H=(-H "Origin: $ORIGIN" -H "Content-Type: application/json")
USER_JAR=$(mktemp)
ADMIN_JAR=$(mktemp)
trap 'rm -f "$USER_JAR" "$ADMIN_JAR"' EXIT

log() { printf '%s\n' "$*"; }

req() {
  local method=$1 path=$2 jar=$3 body=${4:-}
  curl -sS -w "\nHTTP_STATUS:%{http_code}\n" -X "$method" "${ORIGIN_H[@]}" -b "$jar" -c "$jar" \
    -d "$body" "$API$path"
}

log "=== 1. 注册普通用户 integration-$(date +%s)@test.local ==="
EMAIL="integration-$(date +%s)@test.local"
PASS='TestUser1234!'
R=$(req POST /api/auth/register "$USER_JAR" "{\"email\":\"$EMAIL\",\"password\":\"$PASS\"}")
log "$R"

log "=== 2. 保留邮箱 rodericliu@gmail.com → 409 email_reserved ==="
R=$(req POST /api/auth/register "$USER_JAR" '{"email":"rodericliu@gmail.com","password":"secret1234"}')
log "$R"

log "=== 3. 登录普通用户 ==="
R=$(req POST /api/auth/login "$USER_JAR" "{\"email\":\"$EMAIL\",\"password\":\"$PASS\"}")
log "$R"

log "=== 4. GET /api/auth/me ==="
R=$(curl -sS -w "\nHTTP_STATUS:%{http_code}\n" -b "$USER_JAR" "$API/api/auth/me")
log "$R"

UNIQ_SLUG="myLink-$(date +%s)"
log "=== 5. 创建自定义 slug $UNIQ_SLUG ==="
R=$(req POST /api/links "$USER_JAR" "{\"url\":\"https://example.com/target\",\"slug\":\"$UNIQ_SLUG\"}")
log "$R"
LINK_ID=$(echo "$R" | head -n1 | python3 -c "import sys,json; print(json.load(sys.stdin).get('id',''))" 2>/dev/null || true)

log "=== 6. slug 占用 slug_taken ==="
R=$(req POST /api/links "$USER_JAR" "{\"url\":\"https://example.com/other\",\"slug\":\"$UNIQ_SLUG\"}")
log "$R"

log "=== 7. 保留 slug admin → slug_reserved ==="
R=$(req POST /api/links "$USER_JAR" '{"url":"https://example.com/x","slug":"admin"}')
log "$R"

log "=== 8. invalid_url ==="
R=$(req POST /api/links "$USER_JAR" '{"url":"not-a-url","slug":"validSlug1"}')
log "$R"

log "=== 9. invalid_slug (太短) ==="
R=$(req POST /api/links "$USER_JAR" '{"url":"https://example.com/x","slug":"ab"}')
log "$R"

log "=== 10. invalid_expiry (过去) ==="
R=$(req POST /api/links "$USER_JAR" '{"url":"https://example.com/x","slug":"validSlug2","expires_at":"2020-01-01T00:00:00Z"}')
log "$R"

log "=== 11. 列表 GET /api/links ==="
R=$(curl -sS -w "\nHTTP_STATUS:%{http_code}\n" -b "$USER_JAR" "$API/api/links")
log "$R"

log "=== 12. 访问短链产生点击（不跟随跳转，记录短链响应） ==="
REDIR=$(curl -sS -D - -o /dev/null --max-redirs 0 "$API/$UNIQ_SLUG" || true)
log "$REDIR"
REDIR_STATUS=$(echo "$REDIR" | awk 'toupper($1) ~ /^HTTP/ {print $2; exit}')
REDIR_LOC=$(echo "$REDIR" | awk 'tolower($0) ~ /^location:/ {sub(/\r$/,""); print substr($0,index($0,":")+2); exit}')
log "shortlink_status=${REDIR_STATUS:-?} location=${REDIR_LOC:-}"

log "=== 13. 统计 GET /api/links/$LINK_ID/stats ==="
R=$(curl -sS -w "\nHTTP_STATUS:%{http_code}\n" -b "$USER_JAR" "$API/api/links/$LINK_ID/stats")
log "$R"

log "=== 14. 删除链接 ==="
R=$(curl -sS -w "\nHTTP_STATUS:%{http_code}\n" -X DELETE "${ORIGIN_H[@]}" -b "$USER_JAR" "$API/api/links/$LINK_ID")
log "$R"

log "=== 15. 无 Origin 变更请求 → csrf 403 ==="
R=$(curl -sS -w "\nHTTP_STATUS:%{http_code}\n" -X POST -H "Content-Type: application/json" \
  -b "$USER_JAR" -d '{"url":"https://example.com"}' "$API/api/links")
log "$R"

ADMIN_PW_FILE="/agent/repos/gbstudy/backend/.local/admin-bootstrap-password"
if [[ -f "$ADMIN_PW_FILE" ]]; then
  ADMIN_PASS=$(cat "$ADMIN_PW_FILE")
  log "=== 16. 管理员登录 ==="
  R=$(req POST /api/auth/login "$ADMIN_JAR" "{\"email\":\"rodericliu@gmail.com\",\"password\":\"$ADMIN_PASS\"}")
  # redact password in output
  echo "$R" | head -n1
  echo "HTTP_STATUS:$(echo "$R" | grep HTTP_STATUS | cut -d: -f2)"
  log "=== 17. GET /api/admin/links ==="
  R=$(curl -sS -w "\nHTTP_STATUS:%{http_code}\n" -b "$ADMIN_JAR" "$API/api/admin/links")
  log "$R"
  # create link for disable test if needed
  log "=== 18. 普通用户再建链供禁用测试 ==="
  req POST /api/auth/login "$USER_JAR" "{\"email\":\"$EMAIL\",\"password\":\"$PASS\"}" >/dev/null
  DIS_SLUG="disableTest-$(date +%s)"
  R=$(req POST /api/links "$USER_JAR" "{\"url\":\"https://example.com/disable-me\",\"slug\":\"$DIS_SLUG\"}")
  DISABLE_ID=$(echo "$R" | head -n1 | python3 -c "import sys,json; print(json.load(sys.stdin).get('id',''))")
  req POST /api/auth/login "$ADMIN_JAR" "{\"email\":\"rodericliu@gmail.com\",\"password\":\"$ADMIN_PASS\"}" >/dev/null
  log "=== 19. 禁用 $DISABLE_ID ==="
  R=$(curl -sS -w "\nHTTP_STATUS:%{http_code}\n" -X POST "${ORIGIN_H[@]}" -b "$ADMIN_JAR" \
    "$API/api/admin/links/$DISABLE_ID/disable")
  log "$R"
  log "=== 20. 解禁 ==="
  R=$(curl -sS -w "\nHTTP_STATUS:%{http_code}\n" -X POST "${ORIGIN_H[@]}" -b "$ADMIN_JAR" \
    "$API/api/admin/links/$DISABLE_ID/enable")
  log "$R"
fi

log "=== 21. 未登录 /api/links → 401 ==="
R=$(curl -sS -w "\nHTTP_STATUS:%{http_code}\n" "$API/api/links")
log "$R"

log "=== 22. 普通用户 /api/admin/links → 403 ==="
R=$(curl -sS -w "\nHTTP_STATUS:%{http_code}\n" -b "$USER_JAR" "$API/api/admin/links")
log "$R"

log "DONE email=$EMAIL"