package display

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

func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.guard(r.Context()); err != nil {
		respond.NotImplemented(w, h.logger, r, "display")
	}
}

func (h Handler) Upsert(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.guard(r.Context()); err != nil {
		respond.NotImplemented(w, h.logger, r, "display")
	}
}
