// dgraph_import - 存量数据刷入工具
//
// 从 rss_content.dgraph 列读取所有已保存的关系数据（兼容旧版本
// "predicates":{...} 对象格式），并通过 upsert 方式刷入 Dgraph 图数据库。
// Insert 是幂等的（按 name 查询后合并），可重复执行。
//
// 用法:
//
//	go run ./cmd/tools/dgraph_import -f /home/ycd/Data/podcast/config.yaml            # 全量刷入
//	go run ./cmd/tools/dgraph_import -f config.yaml -dry                               # 只解析校验，不写图库
//	go run ./cmd/tools/dgraph_import -f config.yaml -limit 10                          # 只处理前 10 条
package main

import (
	"context"
	"encoding/json"
	"flag"
	"os"
	"strings"

	"podcast/config"
	"podcast/internal/database/models"
	"podcast/pkg/dgraph"
	"podcast/pkg/types"

	log "github.com/youcd/toolkit/log"
)

func main() {
	configFile := flag.String("f", "config.yaml", "配置文件路径")
	dry := flag.Bool("dry", false, "只解析校验，不写入 Dgraph")
	limit := flag.Int("limit", 0, "限制处理条数（0 表示全部）")
	flag.Parse()

	ctx := context.Background()

	cfg, err := config.LoadAppConfig(*configFile)
	if err != nil {
		log.WithCtx(ctx).Error(err)
		os.Exit(1)
	}

	db, err := models.Init(cfg)
	if err != nil {
		log.WithCtx(ctx).Error(err)
		os.Exit(1)
	}

	var items []models.RssContent
	q := db.Where("dgraph IS NOT NULL AND dgraph <> ''")
	if *limit > 0 {
		q = q.Limit(*limit)
	}
	if err := q.Find(&items).Error; err != nil {
		log.WithCtx(ctx).Error(err)
		os.Exit(1)
	}
	log.WithCtx(ctx).Infof("读取到 %d 条含 dgraph 数据的记录", len(items))

	var d *dgraph.Dgraph
	if !*dry {
		d, err = dgraph.New(cfg.Database.Dgraph)
		if err != nil {
			log.WithCtx(ctx).Error(err)
			os.Exit(1)
		}
	}

	ok, parseFail, insertFail := 0, 0, 0
	for _, item := range items {
		var payload types.DgraphPayload
		if err := json.Unmarshal([]byte(strings.TrimSpace(item.Dgraph)), &payload); err != nil {
			parseFail++
			log.WithCtx(ctx).Warnw("解析失败", "id", item.ID, "md5", item.MD5, "error", err)
			continue
		}
		if len(payload.Set) == 0 {
			ok++
			continue
		}
		if *dry {
			ok++
			continue
		}
		if err := d.Insert(ctx, &payload); err != nil {
			insertFail++
			log.WithCtx(ctx).Errorw("刷入失败", "id", item.ID, "md5", item.MD5, "error", err)
			continue
		}
		ok++
	}

	if *dry {
		log.WithCtx(ctx).Infof("[dry-run] 解析成功 %d 条, 解析失败 %d 条", ok, parseFail)
	} else {
		log.WithCtx(ctx).Infof("刷入完成: 成功 %d, 解析失败 %d, 写入失败 %d", ok, parseFail, insertFail)
	}
	if parseFail > 0 || insertFail > 0 {
		if d != nil {
			d.Close()
		}
		os.Exit(1)
	}
}
