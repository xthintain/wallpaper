package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"wallpaper/internal/cache"
	"wallpaper/internal/config"
	"wallpaper/internal/httpapi"
	"wallpaper/internal/modules/asset"
	"wallpaper/internal/modules/display"
	"wallpaper/internal/modules/notify"
	"wallpaper/internal/modules/playback"
	"wallpaper/internal/store"
)

type App struct {
	cfg    config.Config
	logger *slog.Logger
	store  *store.Store
	server *http.Server
}

func New(cfg config.Config, logger *slog.Logger) (*App, error) {
	if err := os.MkdirAll(cfg.DataDir, 0o750); err != nil {
		return nil, fmt.Errorf("创建数据目录: %w", err)
	}
	st, err := store.Open(context.Background(), cfg.DataDir, logger)
	if err != nil {
		return nil, err
	}
	mem := cache.New()
	handler := httpapi.NewHandler(httpapi.Deps{
		Config:   cfg,
		Logger:   logger,
		Store:    st,
		Cache:    mem,
		Asset:    asset.NewService(st),
		Display:  display.NewService(st),
		Playback: playback.NewService(st),
		Notify:   notify.NewService(),
	})
	return &App{
		cfg:    cfg,
		logger: logger,
		store:  st,
		server: &http.Server{
			Addr:              cfg.Listen,
			Handler:           handler,
			ReadHeaderTimeout: 5 * time.Second,
			IdleTimeout:       120 * time.Second,
			// WriteTimeout 保持 0：SSE 会长时间不结束，写超时会把推送通道掐断。
		},
	}, nil
}

func (a *App) Close() {
	if a.store != nil {
		_ = a.store.Close()
	}
}

func (a *App) Handler() http.Handler {
	return a.server.Handler
}

func (a *App) Run(ctx context.Context) error {
	ln, err := net.Listen("tcp", a.cfg.Listen)
	if err != nil {
		return fmt.Errorf("监听 %s: %w", a.cfg.Listen, err)
	}
	errCh := make(chan error, 1)
	go func() {
		err := a.server.Serve(ln)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := a.server.Shutdown(shutdownCtx); err != nil {
			return err
		}
		return <-errCh
	case err := <-errCh:
		return err
	}
}
