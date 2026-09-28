package asset

import (
	"context"
	"errors"

	"wallpaper/internal/store"
)

var ErrNotImplemented = errors.New("not implemented")

// Service 管壁纸登记与包文件。骨架只固定依赖，不写上传和下载。
type Service struct {
	store *store.Store
}

func NewService(st *store.Store) *Service {
	return &Service{store: st}
}

func (s *Service) guard(ctx context.Context) error {
	if s == nil || s.store == nil {
		return errors.New("资产存储未就绪")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return ErrNotImplemented
}
