package service

import (
	"context"
	"fmt"

	"podcast/internal/database/dao"
	"podcast/internal/database/models"
)

// KeyInfoService KeyInfo 业务服务
type KeyInfoService struct {
	keyInfoDao dao.KeyInfoDao
}

// NewKeyInfoService 创建 KeyInfo 服务
func NewKeyInfoService(keyInfoDao dao.KeyInfoDao) *KeyInfoService {
	return &KeyInfoService{keyInfoDao: keyInfoDao}
}

// Create 创建
func (s *KeyInfoService) Create(ctx context.Context, keyInfo *models.KeyInfo) error {
	if err := s.keyInfoDao.Create(ctx, keyInfo); err != nil {
		return fmt.Errorf("创建 KeyInfo 失败: %w", err)
	}
	return nil
}

// FindAll 获取全部
func (s *KeyInfoService) FindAll(ctx context.Context) ([]*models.KeyInfo, error) {
	keyInfos, err := s.keyInfoDao.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取全部 KeyInfo 失败: %w", err)
	}
	return keyInfos, nil
}

// FindByID 根据 ID 获取
func (s *KeyInfoService) FindByID(ctx context.Context, id int) (*models.KeyInfo, error) {
	keyInfo, err := s.keyInfoDao.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("获取 KeyInfo %d 失败: %w", id, err)
	}
	return keyInfo, nil
}

// FindByKeyName 根据 KeyName 获取
func (s *KeyInfoService) FindByKeyName(ctx context.Context, keyName string) (*models.KeyInfo, error) {
	keyInfo, err := s.keyInfoDao.FindByKeyName(ctx, keyName)
	if err != nil {
		return nil, fmt.Errorf("获取 KeyInfo %s 失败: %w", keyName, err)
	}
	return keyInfo, nil
}

// FindByGenre 根据 Genre 获取列表
func (s *KeyInfoService) FindByGenre(ctx context.Context, genre int) ([]*models.KeyInfo, error) {
	keyInfos, err := s.keyInfoDao.FindByGenre(ctx, genre)
	if err != nil {
		return nil, fmt.Errorf("获取 Genre %d 的 KeyInfo 列表失败: %w", genre, err)
	}
	return keyInfos, nil
}

// FindByKeynameAndGenre 根据 Keyname 与 Genre 获取
func (s *KeyInfoService) FindByKeynameAndGenre(ctx context.Context, keyname string, genre int) (*models.KeyInfo, error) {
	keyInfo, err := s.keyInfoDao.FindByKeynameAndGenre(ctx, keyname, genre)
	if err != nil {
		return nil, fmt.Errorf("获取 KeyInfo %s (genre=%d) 失败: %w", keyname, genre, err)
	}
	return keyInfo, nil
}

// Update 更新
func (s *KeyInfoService) Update(ctx context.Context, keyInfo *models.KeyInfo) error {
	if err := s.keyInfoDao.Update(ctx, keyInfo); err != nil {
		return fmt.Errorf("更新 KeyInfo 失败: %w", err)
	}
	return nil
}

// Delete 删除
func (s *KeyInfoService) Delete(ctx context.Context, keyInfo *models.KeyInfo) error {
	if err := s.keyInfoDao.Delete(ctx, keyInfo); err != nil {
		return fmt.Errorf("删除 KeyInfo 失败: %w", err)
	}
	return nil
}
