package middleware

import (
	"context"
	"net/http"

	"github.com/rodericliu/gbstudy/backend/internal/auth"
	"github.com/rodericliu/gbstudy/backend/internal/config"
	"github.com/rodericliu/gbstudy/backend/internal/httpx"
)

type ctxKey int

const userKey ctxKey = 1

func WithUser(u *auth.SessionUser) context.Context {
	return context.WithValue(context.Background(), userKey, u)
}

func UserFrom(ctx context.Context) *auth.SessionUser {
	u, _ := ctx.Value(userKey).(*auth.SessionUser)
	return u
}

type Services struct {
	Config  config.Config
	Session func(ctx context.Context, token string) (*auth.SessionUser, error)
}

func Session(svc Services) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := r.Cookie(auth.SessionCookieName)
			if err == nil && c.Value != "" {
				if u, err := svc.Session(r.Context(), c.Value); err == nil && u != nil {
					r = r.WithContext(context.WithValue(r.Context(), userKey, u))
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func RequireLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if UserFrom(r.Context()) == nil {
			httpx.Error(w, http.StatusUnauthorized, "unauthorized", "请先登录")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := UserFrom(r.Context())
		if u == nil || !u.IsAdmin {
			httpx.Error(w, http.StatusForbidden, "forbidden", "需要管理员权限")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func CSRF(cfg config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
				if !cfg.SameOrigin(r.Header.Get("Origin"), r.Header.Get("Referer")) {
					httpx.Error(w, http.StatusForbidden, "csrf", "来源校验失败")
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}