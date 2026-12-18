package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/rodericliu/gbstudy/backend/internal/httpx"
	"github.com/rodericliu/gbstudy/backend/internal/link"
	"github.com/rodericliu/gbstudy/backend/internal/service"
	"github.com/rodericliu/gbstudy/backend/internal/middleware"
	"github.com/rodericliu/gbstudy/backend/internal/reserved"
)

type Links struct {
	Store   *link.Store
	Service *service.Link
}

type createLinkReq struct {
	URL       string     `json:"url"`
	Slug      string     `json:"slug"`
	ExpiresAt *time.Time `json:"expires_at"`
}

func (h *Links) Create(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFrom(r.Context())
	var req createLinkReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "请求体无效")
		return
	}
	req.URL = strings.TrimSpace(req.URL)
	if req.URL == "" {
		httpx.Error(w, http.StatusBadRequest, "invalid_url", "url 必填")
		return
	}
	pu, err := url.Parse(req.URL)
	if err != nil || (pu.Scheme != "http" && pu.Scheme != "https") || pu.Host == "" {
		httpx.Error(w, http.StatusBadRequest, "invalid_url", "仅支持 http/https")
		return
	}
	if req.ExpiresAt != nil && !req.ExpiresAt.After(time.Now().UTC()) {
		httpx.Error(w, http.StatusBadRequest, "invalid_expiry", "expires_at 必须是未来时间")
		return
	}

	slug := strings.TrimSpace(req.Slug)
	if slug == "" {
		const maxTries = 8
		for i := 0; i < maxTries; i++ {
			candidate, err := link.RandomSlug()
			if err != nil {
				httpx.Error(w, http.StatusInternalServerError, "internal", "服务器错误")
				return
			}
			if reserved.IsReservedSlug(candidate) {
				continue
			}
			row, err := h.Store.Create(r.Context(), u.UserID, candidate, req.URL, req.ExpiresAt)
			if errors.Is(err, link.ErrSlugTaken) {
				continue
			}
			if err != nil {
				httpx.Error(w, http.StatusInternalServerError, "internal", "服务器错误")
				return
			}
			h.Service.WriteCache(r.Context(), row)
			httpx.JSON(w, http.StatusCreated, link.ToAPIItem(row, time.Now().UTC()))
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "internal", "无法生成 slug")
		return
	}

	if !reserved.ValidSlugFormat(slug) {
		httpx.Error(w, http.StatusBadRequest, "invalid_slug", "slug 格式无效")
		return
	}
	if reserved.IsReservedSlug(slug) {
		httpx.Error(w, http.StatusBadRequest, "slug_reserved", "slug 为保留字")
		return
	}
	row, err := h.Store.Create(r.Context(), u.UserID, slug, req.URL, req.ExpiresAt)
	if errors.Is(err, link.ErrSlugTaken) {
		httpx.Error(w, http.StatusConflict, "slug_taken", "slug 已被占用")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "服务器错误")
		return
	}
	h.Service.WriteCache(r.Context(), row)
	httpx.JSON(w, http.StatusCreated, link.ToAPIItem(row, time.Now().UTC()))
}

func (h *Links) List(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFrom(r.Context())
	rows, err := h.Store.ListByOwner(r.Context(), u.UserID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "服务器错误")
		return
	}
	now := time.Now().UTC()
	items := make([]link.APIItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, link.ToAPIItem(row, now))
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"links": items})
}

func (h *Links) Delete(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFrom(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_id", "id 无效")
		return
	}
	row, err := h.Store.SoftDelete(r.Context(), id, u.UserID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "服务器错误")
		return
	}
	if row.ID == 0 {
		httpx.Error(w, http.StatusNotFound, "not_found", "短链不存在")
		return
	}
	h.Service.WriteCache(r.Context(), row)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Links) Stats(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFrom(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_id", "id 无效")
		return
	}
	row, err := h.Store.GetOwned(r.Context(), id, u.UserID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "服务器错误")
		return
	}
	if row.ID == 0 || row.DeletedAt != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "短链不存在")
		return
	}
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "服务器错误")
		return
	}
	days, err := h.Store.StatsLast30Days(r.Context(), id, loc)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "服务器错误")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"days": days})
}