package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"wallpaper/internal/cache"
	"wallpaper/internal/logx"
	"wallpaper/internal/respond"
	"wallpaper/internal/store"
)

type healthHTTP struct {
	store  *store.Store
	cache  *cache.Memory
	logger *slog.Logger
}

func healthHandler(st *store.Store, mem *cache.Memory, logger *slog.Logger) healthHTTP {
	return healthHTTP{store: st, cache: mem, logger: logger}
}

func (h healthHTTP) live(w http.ResponseWriter, r *http.Request) {
	respond.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h healthHTTP) ready(w http.ResponseWriter, r *http.Request) {
	const key = "db_ready"
	if _, ok := h.cache.Get(key); ok {
		logx.WithModule(r.Context(), h.logger, "health").Debug("就绪检查命中缓存")
		respond.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}
	if err := h.store.Ping(r.Context()); err != nil {
		logx.WithModule(r.Context(), h.logger, "health").Error("就绪检查失败", "err", err.Error())
		respond.Error(w, http.StatusServiceUnavailable, "not_ready", "数据库不可用", map[string]any{})
		return
	}
	h.cache.Set(key, "ok", time.Second)
	respond.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
