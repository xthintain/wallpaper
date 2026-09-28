package respond

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"wallpaper/internal/logx"
)

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details"`
}

func Error(w http.ResponseWriter, status int, code, message string, details any) {
	if details == nil {
		details = map[string]any{}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(ErrorBody{Code: code, Message: message, Details: details})
}

func JSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func NotImplemented(w http.ResponseWriter, logger *slog.Logger, r *http.Request, module string) {
	logx.WithModule(r.Context(), logger, module).Warn("功能尚未实现", "path", r.URL.Path)
	Error(w, http.StatusNotImplemented, "not_implemented", "功能尚未实现", map[string]any{"path": r.URL.Path})
}
