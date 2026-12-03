package service

import (
	"context"

	"podcast/internal/database/models"
)

// genreKeyInfoService 按固定 Genre 过滤的 KeyInfo 服务实现（Prompt/Template 共享）
type genreKeyInfoService struct {
	keyInfo *KeyInfoService
	genre   int
	errType error
}

// Create 创建（强制固定 Genre）
func (s *genreKeyInfoService) Create(ctx context.Context, item *models.KeyInfo) error {
	item.Genre = s.genre
	return s.keyInfo.Create(ctx, item)
}

// FindAll 获取所有该 Genre 的记录
func (s *genreKeyInfoService) FindAll(ctx context.Context) ([]*models.KeyInfo, error) {
	return s.keyInfo.FindByGenre(ctx, s.genre)
}

// FindByID 根据 ID 获取，并校验为固定 Genre 类型
func (s *genreKeyInfoService) FindByID(ctx context.Context, id int) (*models.KeyInfo, error) {
	item, err := s.keyInfo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if item.Genre != s.genre {
		return nil, s.errType
	}
	return item, nil
}

// FindByKeyname 根据 keyname 获取
func (s *genreKeyInfoService) FindByKeyname(ctx context.Context, keyname string) (*models.KeyInfo, error) {
	return s.keyInfo.FindByKeynameAndGenre(ctx, keyname, s.genre)
}

// Update 更新（强制固定 Genre）
func (s *genreKeyInfoService) Update(ctx context.Context, item *models.KeyInfo) error {
	item.Genre = s.genre
	return s.keyInfo.Update(ctx, item)
}

// Delete 删除（需先校验为固定 Genre 类型）
func (s *genreKeyInfoService) Delete(ctx context.Context, id int) error {
	item, err := s.FindByID(ctx, id)
	if err != nil {
		return err
	}
	return s.keyInfo.Delete(ctx, item)
}
