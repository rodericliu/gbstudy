package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rodericliu/gbstudy/backend/internal/auth"
	"github.com/rodericliu/gbstudy/backend/internal/httpx"
	"github.com/rodericliu/gbstudy/backend/internal/middleware"
	"github.com/rodericliu/gbstudy/backend/internal/reserved"
	"github.com/rodericliu/gbstudy/backend/internal/user"
)

type Auth struct {
	Pool       *pgxpool.Pool
	Users      *user.Store
	SessionTTL time.Duration
}

type registerReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type meResp struct {
	Email   string `json:"email"`
	IsAdmin bool   `json:"is_admin"`
}

func (h *Auth) Register(w http.ResponseWriter, r *http.Request) {
	var req registerReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "请求体无效")
		return
	}
	norm := user.NormalizeRegisterInput(req.Email)
	if norm == "" || req.Password == "" {
		httpx.Error(w, http.StatusBadRequest, "invalid_input", "邮箱和密码必填")
		return
	}
	if reserved.IsReservedEmail(norm) {
		httpx.Error(w, http.StatusConflict, "email_reserved", "该邮箱不可注册")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "服务器错误")
		return
	}
	u, err := h.Users.Create(r.Context(), norm, hash, false)
	if err != nil {
		if isUniqueViolation(err) {
			httpx.Error(w, http.StatusConflict, "email_taken", "邮箱已被注册")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "internal", "服务器错误")
		return
	}
	h.issueSession(w, r, u.ID)
	httpx.JSON(w, http.StatusCreated, meResp{Email: u.Email, IsAdmin: u.IsAdmin})
}

func (h *Auth) Login(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "请求体无效")
		return
	}
	norm := user.NormalizeRegisterInput(req.Email)
	u, err := h.Users.ByNormalizedEmail(r.Context(), norm)
	if err != nil || u.ID == 0 {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized", "邮箱或密码错误")
		return
	}
	if u.PasswordHash == nil || *u.PasswordHash == "" {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized", "邮箱或密码错误")
		return
	}
	if !auth.VerifyPassword(*u.PasswordHash, req.Password) {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized", "邮箱或密码错误")
		return
	}
	h.issueSession(w, r, u.ID)
	httpx.JSON(w, http.StatusOK, meResp{Email: u.Email, IsAdmin: u.IsAdmin})
}

func (h *Auth) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(auth.SessionCookieName); err == nil {
		if hash, err := auth.TokenHashFromCookie(c.Value); err == nil {
			_ = auth.RevokeSession(r.Context(), h.Pool, hash)
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	w.WriteHeader(http.StatusNoContent)
}

func (h *Auth) Me(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFrom(r.Context())
	if u == nil {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized", "请先登录")
		return
	}
	httpx.JSON(w, http.StatusOK, meResp{Email: u.Email, IsAdmin: u.IsAdmin})
}

func (h *Auth) issueSession(w http.ResponseWriter, r *http.Request, userID int64) {
	token, expires, err := auth.CreateSession(r.Context(), h.Pool, userID, h.SessionTTL)
	if err != nil {
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}