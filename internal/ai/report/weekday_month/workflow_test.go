package weekday_month

import (
	"context"
	"testing"

	"podcast/config"
	"podcast/internal/database/models"

	"github.com/youcd/toolkit/log"
)

func init() {
	c, err := config.LoadAppConfig("/home/ycd/self_data/source_code/podcast/config/config.yaml")
	if err != nil {
		panic(err)
	}
	log.WithCtx(context.Background()).Infof("%#v", c)
	if _, err := models.Init(c); err != nil {
		panic(err)
	}
	//// 初始化Redis客户端
	// if err := pkg.InitRedisClient(); err != nil {
	//	log.Errorf("警告: Redis初始化失败: %v", err)
	//}
}

func TestNew(t *testing.T) {
	c, err := New(context.Background(), config.Cfg.LLM.Summary)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = c.Invoke(context.Background(), "本周AI周报")
}
