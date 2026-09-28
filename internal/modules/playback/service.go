package playback

import (
	"context"
	"errors"

	"wallpaper/internal/store"
)

var ErrNotImplemented = errors.New("not implemented")

// Service 管每块屏的壁纸绑定、播放状态和属性。骨架不落会话。
type Service struct {
	store *store.Store
}

func NewService(st *store.Store) *Service {
	return &Service{store: st}
}

func (s *Service) guard(ctx context.Context) error {
	if s == nil || s.store == nil {
		return errors.New("会话存储未就绪")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return ErrNotImplemented
}
