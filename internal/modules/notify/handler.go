package notify

import (
	"fmt"
	"log/slog"
	"net/http"

	"wallpaper/internal/logx"
	"wallpaper/internal/respond"
)

type Handler struct {
	svc    *Service
	logger *slog.Logger
}

func NewHandler(svc *Service, logger *slog.Logger) Handler {
	return Handler{svc: svc, logger: logger}
}

// Events 是服务端单向推送的骨架。连上后先回一条带 requestId 的 ready，再挂到客户端断开。
func (h Handler) Events(w http.ResponseWriter, r *http.Request) {
	if h.svc == nil {
		respond.Error(w, http.StatusInternalServerError, "unavailable", "推送通道未就绪", map[string]any{})
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		respond.Error(w, http.StatusInternalServerError, "unavailable", "响应不支持流式写出", map[string]any{})
		return
	}
	meta := logx.MetaFrom(r.Context())
	requestID := ""
	if meta != nil {
		requestID = meta.RequestID
	}
	logger := logx.WithModule(r.Context(), h.logger, "notify")
	logger.Info("sse 已连接", "sessionId", requestID)

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	fmt.Fprintf(w, "event: ready\ndata: {\"requestId\":%q}\n\n", requestID)
	flusher.Flush()
	logger.Info("sse 已发送", "event", "ready", "sessionId", requestID)

	<-r.Context().Done()
	logger.Info("sse 已断开", "sessionId", requestID, "reason", "client_closed")
}
