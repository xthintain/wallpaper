package httpapi

import (
	"log/slog"
	"net/http"

	"wallpaper/internal/cache"
	"wallpaper/internal/config"
	"wallpaper/internal/modules/asset"
	"wallpaper/internal/modules/display"
	"wallpaper/internal/modules/notify"
	"wallpaper/internal/modules/playback"
	"wallpaper/internal/store"
)

// Deps 是 HTTP 入口的依赖。路由岔路口只从这里取分支，不在处理函数里再找全局对象。
type Deps struct {
	Config   config.Config
	Logger   *slog.Logger
	Store    *store.Store
	Cache    *cache.Memory
	Asset    *asset.Service
	Display  *display.Service
	Playback *playback.Service
	Notify   *notify.Service
}

// NewHandler 是请求链路的集线点。
// 公开分支：/health、/ready。
// 受保护分支：资产、显示器、播放会话、SSE。鉴权只挂在这一支。
func NewHandler(deps Deps) http.Handler {
	logger := deps.Logger
	protected := apiKeyMiddleware(deps.Config.Auth.APIKey, logger)
	assets := asset.NewHandler(deps.Asset, logger)
	displays := display.NewHandler(deps.Display, logger)
	plays := playback.NewHandler(deps.Playback, logger)
	events := notify.NewHandler(deps.Notify, logger)
	health := healthHandler(deps.Store, deps.Cache, logger)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health.live)
	mux.HandleFunc("GET /ready", health.ready)

	protect := func(h http.HandlerFunc) http.Handler {
		return protected(h)
	}
	mux.Handle("GET /events", protect(events.Events))

	mux.Handle("GET /wallpapers", protect(assets.List))
	mux.Handle("POST /wallpapers", protect(assets.Create))
	mux.Handle("GET /wallpapers/{id}", protect(assets.Get))
	mux.Handle("DELETE /wallpapers/{id}", protect(assets.Delete))
	mux.Handle("PUT /wallpapers/{id}/package", protect(assets.PutPackage))
	mux.Handle("GET /wallpapers/{id}/package", protect(assets.GetPackage))

	mux.Handle("GET /displays", protect(displays.List))
	mux.Handle("PUT /displays", protect(displays.Upsert))

	mux.Handle("GET /playback/{displayId}", protect(plays.Get))
	mux.Handle("PUT /playback/{displayId}", protect(plays.Put))

	limit := newLimiter(deps.Config.RateLimitPerMinute)
	return requestIDMiddleware(
		corsMiddleware(deps.Config.AllowedOrigins, logger)(
			rateLimitMiddleware(limit, logger)(
				accessLogMiddleware(logger)(mux),
			),
		),
	)
}
