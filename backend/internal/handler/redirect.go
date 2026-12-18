package handler

import (
	"log"
	"net/http"

	"github.com/rodericliu/gbstudy/backend/internal/config"
	"github.com/rodericliu/gbstudy/backend/internal/httpx"
	"github.com/rodericliu/gbstudy/backend/internal/link"
	"github.com/rodericliu/gbstudy/backend/internal/service"
	"github.com/rodericliu/gbstudy/backend/internal/netx"
)

type Redirect struct {
	Service *service.Link
	Store   *link.Store
	Config  config.Config
}

func (h *Redirect) ServeSlug(w http.ResponseWriter, r *http.Request, slug string) {
	reason, target, row, err := h.Service.Resolve(r.Context(), slug)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "服务器错误")
		return
	}
	switch reason {
	case link.ReasonNotFound:
		httpx.HTMLHint(w, http.StatusNotFound, "not_found", "短链不存在", "短链不存在")
		return
	case link.ReasonDisabled:
		httpx.HTMLHint(w, http.StatusGone, "disabled", "短链已被禁用", "短链已被禁用")
		return
	case link.ReasonExpired:
		httpx.HTMLHint(w, http.StatusGone, "expired", "短链已过期", "短链已过期")
		return
	case link.ReasonActive:
		if row.ID == 0 {
			full, err := h.Store.GetBySlug(r.Context(), slug)
			if err == nil {
				row = full
			}
		}
		if row.ID != 0 {
			ip := netx.ClientIP(r, h.Config)
			ipHash := netx.IPHash(h.Config.IPHMACKey, ip)
			if err := h.Store.RecordClick(r.Context(), row.ID, r.UserAgent(), ipHash); err != nil {
				log.Printf("record click link=%d: %v", row.ID, err)
			}
		}
		http.Redirect(w, r, target, http.StatusFound)
		return
	default:
		httpx.HTMLHint(w, http.StatusNotFound, "not_found", "短链不存在", "短链不存在")
	}
}