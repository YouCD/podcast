package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"podcast/internal/ai/pgvector"
	"podcast/internal/database/dao"
	"podcast/internal/database/models"
	dgraphC "podcast/pkg/dgraph"
	"podcast/pkg/types"

	"github.com/youcd/toolkit/log"
)

func save(ctx context.Context, rssItems []*types.RSSItem, cfg *types.RagConfig, pgVector *pgvector.PgVector) ([]*types.RSSItem, error) {
	log.WithCtx(ctx).Infof("[阶段7/7] 开始保存到数据库，共 %d 条", len(rssItems))
	rssContentDao := dao.NewRssContentDao(models.GetDb())

	dbData, pgvectorData := collectNewContent(ctx, rssItems, rssContentDao)
	if err := rssContentDao.BatchCreate(ctx, dbData...); err != nil {
		log.WithCtx(ctx).Errorf("保存RSS项目到数据库失败: %v", err)
	} else {
		log.WithCtx(ctx).Info("数据库保存完成")
		// 数据库保存成功后，写入缓存和DedupCollection
		fillDedupCache(ctx, rssItems, pgVector, cfg.PgVector.DedupCollection)
	}

	for _, item := range pgvectorData {
		if err := saveToPgVector(ctx, item, cfg); err != nil {
			log.WithCtx(ctx).Errorf("保存RSS项目到 PgVector,item :%v  err: %v", item, err)
		}
	}

	// 保存知识图谱数据到 Dgraph
	if err := saveToDgraph(ctx, pgvectorData, cfg.DgraphHost); err != nil {
		log.WithCtx(ctx).Error("保存RSS项目到 Dgraph,err: %v", err)
	}
	log.WithCtx(ctx).Info("[阶段7/7] 保存完成")
	return rssItems, nil
}

// collectNewContent 检查 MD5 去重，拆分出新增记录与需要写入 PgVector 的记录
func collectNewContent(ctx context.Context, rssItems []*types.RSSItem, rssContentDao dao.RssContentDao) ([]*models.RssContent, []*models.RssContent) {
	var dbData, pgvectorData []*models.RssContent
	for _, item := range rssItems {
		// 检查是否已存在相同MD5的内容
		existingPost, err := rssContentDao.FindByMD5(ctx, item.MD5)
		if err != nil {
			log.WithCtx(ctx).Errorf("查询数据库失败: %v", err)
			continue
		}
		if len(existingPost) == 0 {
			// 创建新记录（截断超出数据库列长度的字段，避免整批写入失败）
			post := buildNewPost(item)
			dbData = append(dbData, &post)
			if item.Categories != "low_quality" {
				pgvectorData = append(pgvectorData, &post)
			}
			continue
		}
		if len(existingPost) == 1 && existingPost[0].LLMResult == "" {
			// 更新已存在的记录（仅当LLMResult为空时）
			dataMap := map[string]any{
				"llm_result": item.LLMResult,
				"categories": item.Categories,
			}
			if err := rssContentDao.UpdateByFields(ctx, dao.FieldKv{Field: "id", Value: existingPost[0].ID}, dataMap); err != nil {
				log.WithCtx(ctx).Error("更新RSS项目到数据库失败: %v", err)
			}
		}
	}
	return dbData, pgvectorData
}

// buildNewPost 构建新数据库记录（截断超出数据库列长度的字段，避免整批写入失败）
func buildNewPost(item *types.RSSItem) models.RssContent {
	if item.Date.IsZero() {
		item.Date = time.Now()
	}
	now := time.Now()
	return models.RssContent{
		Title:      truncateRunes(item.Title, 255),
		Content:    item.Content,
		Date:       item.Date,
		Categories: truncateRunes(item.Categories, 100),
		Source:     truncateRunes(item.Source, 100),
		Link:       truncateRunes(item.Link, 255),
		MD5:        item.MD5,
		LLMResult:  item.LLMResult,
		Dgraph:     item.Dgraph,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
}

// fillDedupCache 写入向量缓存与语义去重集合
func fillDedupCache(ctx context.Context, rssItems []*types.RSSItem, pgVector *pgvector.PgVector, dedupCollection string) {
	for _, item := range rssItems {
		if len(item.Vector) == 0 {
			continue
		}
		cacheStore.Set(item.Title, item.Vector, 24*time.Hour)
		log.WithCtx(ctx).Debugw("cache_set after save", "title", item.Title)
		// 插入到DedupCollection用于语义去重
		if err := pgVector.Insert(ctx, item.Date, item.MD5, item.Title, item.Vector, dedupCollection); err != nil {
			log.WithCtx(ctx).Errorw("dedup_collection_insert failed", "title", item.Title, "error", err)
		} else {
			log.WithCtx(ctx).Debugw("dedup_collection_insert success", "title", item.Title)
		}
	}
}

// saveToDgraph 将知识图谱数据保存到 Dgraph（创建客户端失败时跳过）
func saveToDgraph(ctx context.Context, items []*models.RssContent, dgraphHost string) error {
	d, err := dgraphC.New(dgraphHost)
	if err != nil {
		return fmt.Errorf("创建 Dgraph 客户端失败: %w", err)
	}
	defer d.Close()

	for _, item := range items {
		var payload types.DgraphPayload
		if err := json.Unmarshal([]byte(item.Dgraph), &payload); err != nil {
			log.WithCtx(ctx).Errorf("解析Dgraph数据失败: %v", err)
			continue
		}
		if len(payload.Set) == 0 {
			continue
		}
		if err := d.Insert(ctx, &payload); err != nil {
			log.WithCtx(ctx).Errorf("保存 Dgraph err: %v", err)
		}
	}
	return nil
}

// truncateRunes 将字符串截断为最多 maxRunes 个字符（按 rune 计算，避免截断多字节中文）
func truncateRunes(s string, maxRunes int) string {
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return string(r[:maxRunes])
}
