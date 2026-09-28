package playback

import (
	"log/slog"
	"net/http"

	"wallpaper/internal/respond"
)

type Handler struct {
	svc    *Service
	logger *slog.Logger
}

func NewHandler(svc *Service, logger *slog.Logger) Handler {
	return Handler{svc: svc, logger: logger}
}

func (h Handler) Get(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.guard(r.Context()); err != nil {
		respond.NotImplemented(w, h.logger, r, "playback")
	}
}

func (h Handler) Put(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.guard(r.Context()); err != nil {
		respond.NotImplemented(w, h.logger, r, "playback")
	}
}
