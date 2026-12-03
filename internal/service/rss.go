package service

import (
	"context"
	"fmt"

	"podcast/internal/database/dao"
	"podcast/internal/database/models"
)

// RssService RSS/Feed 业务服务
type RssService struct {
	rssDao dao.RssContentDao
}

// NewRssService 创建 RSS 服务
func NewRssService(rssDao dao.RssContentDao) *RssService {
	return &RssService{rssDao: rssDao}
}

// FindAll 获取所有 RSS 内容
func (s *RssService) FindAll(ctx context.Context) ([]*models.RssContent, error) {
	list, err := s.rssDao.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("查询所有 RSS 内容失败: %w", err)
	}
	return list, nil
}

// FindByID 根据 ID 获取
func (s *RssService) FindByID(ctx context.Context, id string) (*models.RssContent, error) {
	content, err := s.rssDao.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("按 ID 查询 RSS 内容失败: %w", err)
	}
	return content, nil
}

// FindByIDWithLLMHTML 根据 ID 获取（含 LLM 内容）
func (s *RssService) FindByIDWithLLMHTML(ctx context.Context, id string) (*models.RssContent, error) {
	content, err := s.rssDao.FindByIDWithLLMHTML(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("按 ID 查询 RSS 内容（含 LLM HTML）失败: %w", err)
	}
	return content, nil
}

// FindByIDWithNextLLMHTML 根据当前 ID 获取同分类下一条
func (s *RssService) FindByIDWithNextLLMHTML(ctx context.Context, id, categories string, withCreatedAt bool) (*models.RssContent, error) {
	content, err := s.rssDao.FindByIDWithNextLLMHTML(ctx, id, categories, withCreatedAt)
	if err != nil {
		return nil, fmt.Errorf("按 ID 查询同分类下一条 RSS 内容失败: %w", err)
	}
	return content, nil
}

// Save 保存（创建或更新）
func (s *RssService) Save(ctx context.Context, post *models.RssContent) error {
	if err := s.rssDao.Save(ctx, post); err != nil {
		return fmt.Errorf("保存 RSS 内容失败: %w", err)
	}
	return nil
}

// UpdateByFields 按条件更新指定字段
func (s *RssService) UpdateByFields(ctx context.Context, field dao.FieldKv, data map[string]any) error {
	if err := s.rssDao.UpdateByFields(ctx, field, data); err != nil {
		return fmt.Errorf("按字段更新 RSS 内容失败: %w", err)
	}
	return nil
}

// FindByMD5 根据 MD5 查询
func (s *RssService) FindByMD5(ctx context.Context, md5 string) ([]*models.RssContent, error) {
	list, err := s.rssDao.FindByMD5(ctx, md5)
	if err != nil {
		return nil, fmt.Errorf("按 MD5 查询 RSS 内容失败: %w", err)
	}
	return list, nil
}

// FindAllCategories 获取所有分类
func (s *RssService) FindAllCategories(ctx context.Context) ([]string, error) {
	categories, err := s.rssDao.FindAllCategories(ctx)
	if err != nil {
		return nil, fmt.Errorf("查询所有 RSS 分类失败: %w", err)
	}
	return categories, nil
}

// FindByCategory24H 指定分类最近 24 小时
func (s *RssService) FindByCategory24H(ctx context.Context, category string) ([]*models.RssContent, error) {
	list, err := s.rssDao.FindByCategory24H(ctx, category)
	if err != nil {
		return nil, fmt.Errorf("查询分类 %s 最近 24 小时 RSS 内容失败: %w", category, err)
	}
	return list, nil
}

// FindBy24H 最近 24 小时内容
func (s *RssService) FindBy24H(ctx context.Context) ([]*models.RssContent, error) {
	list, err := s.rssDao.FindBy24H(ctx)
	if err != nil {
		return nil, fmt.Errorf("查询最近 24 小时 RSS 内容失败: %w", err)
	}
	return list, nil
}

// FindRead24H 最近 24 小时已读
func (s *RssService) FindRead24H(ctx context.Context) ([]*models.RssContent, error) {
	list, err := s.rssDao.FindRead24H(ctx)
	if err != nil {
		return nil, fmt.Errorf("查询最近 24 小时已读 RSS 内容失败: %w", err)
	}
	return list, nil
}

// FindNotReadContent 未读内容
func (s *RssService) FindNotReadContent(ctx context.Context) ([]*models.RssContent, error) {
	list, err := s.rssDao.FindNotReadContent(ctx)
	if err != nil {
		return nil, fmt.Errorf("查询未读 RSS 内容失败: %w", err)
	}
	return list, nil
}

// Today24HLowQuality 今日 24 小时低质量数量
func (s *RssService) Today24HLowQuality(ctx context.Context) (int64, error) {
	count, err := s.rssDao.Today24HLowQuality(ctx)
	if err != nil {
		return 0, fmt.Errorf("查询今日 24 小时低质量数量失败: %w", err)
	}
	return count, nil
}

// Today24HRead 今日 24 小时已读数量
func (s *RssService) Today24HRead(ctx context.Context) (int64, error) {
	count, err := s.rssDao.Today24HRead(ctx)
	if err != nil {
		return 0, fmt.Errorf("查询今日 24 小时已读数量失败: %w", err)
	}
	return count, nil
}

// UpdateTimeStay 更新阅读时长（业务封装：先查再更新）
func (s *RssService) UpdateTimeStay(ctx context.Context, md5 string, timeStay int) error {
	list, err := s.rssDao.FindByMD5(ctx, md5)
	if err != nil {
		return fmt.Errorf("按 MD5 查询 RSS 内容失败: %w", err)
	}
	if len(list) == 0 {
		return errRssNotFound
	}
	return s.UpdateByFields(ctx, dao.FieldKv{Field: "md5", Value: md5}, map[string]any{
		"time_stay": timeStay,
	})
}
