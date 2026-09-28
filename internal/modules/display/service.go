package display

import (
	"context"
	"errors"

	"wallpaper/internal/store"
)

var ErrNotImplemented = errors.New("not implemented")

// Service 保存代理上报的显示器。骨架不接收上报内容。
type Service struct {
	store *store.Store
}

func NewService(st *store.Store) *Service {
	return &Service{store: st}
}

func (s *Service) guard(ctx context.Context) error {
	if s == nil || s.store == nil {
		return errors.New("显示器存储未就绪")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return ErrNotImplemented
}
