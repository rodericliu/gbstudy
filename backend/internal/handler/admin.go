package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/rodericliu/gbstudy/backend/internal/httpx"
	"github.com/rodericliu/gbstudy/backend/internal/link"
	"github.com/rodericliu/gbstudy/backend/internal/service"
)

type Admin struct {
	Store   *link.Store
	Service *service.Link
}

func (h *Admin) ListLinks(w http.ResponseWriter, r *http.Request) {
	rows, err := h.Store.ListAll(r.Context())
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

func (h *Admin) Disable(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_id", "id 无效")
		return
	}
	row, err := h.Store.SetDisabled(r.Context(), id, true)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "服务器错误")
		return
	}
	if row.ID == 0 {
		httpx.Error(w, http.StatusNotFound, "not_found", "短链不存在")
		return
	}
	h.Service.WriteCache(r.Context(), row)
	httpx.JSON(w, http.StatusOK, link.ToAPIItem(row, time.Now().UTC()))
}

func (h *Admin) Enable(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_id", "id 无效")
		return
	}
	row, err := h.Store.SetDisabled(r.Context(), id, false)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "服务器错误")
		return
	}
	if row.ID == 0 {
		httpx.Error(w, http.StatusNotFound, "not_found", "短链不存在")
		return
	}
	h.Service.WriteCache(r.Context(), row)
	httpx.JSON(w, http.StatusOK, link.ToAPIItem(row, time.Now().UTC()))
}