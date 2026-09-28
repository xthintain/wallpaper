package notify

import "errors"

var ErrNotImplemented = errors.New("not implemented")

// Service 预留给业务事件。当前 SSE 只证明通道能连上，不推壁纸变更。
type Service struct{}

func NewService() *Service {
	return &Service{}
}
