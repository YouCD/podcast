package daily

import (
	"context"
	"fmt"
	"os"
	"path"
	"time"

	"podcast/pkg/types"

	"podcast/pkg/byte_dance"

	"github.com/youcd/toolkit/log"
)

type PodcastConfig struct {
	PodcastDir           string
	ByteDanceAppID       string
	ByteDanceAccessToken string
}

func generatePodcastVideo(ctx context.Context, cfg *types.Podcast, state *graphState) (*graphState, error) {
	if state.Report.PodcastContent == "" {
		log.WithCtx(ctx).Warnf("播客文本内容为空")
		return state, nil
	}
	log.WithCtx(ctx).Info("播客音频生成开始")

	// 构造配置（依赖注入）

	file, err := genPodcastVideo(ctx, cfg, state.Report.PodcastContent)
	if err != nil {
		log.WithCtx(ctx).Errorf("播客文件生成失败：%s", err)
		return state, nil
	}

	state.Report.PodcastMP3URL = file
	log.WithCtx(ctx).Info("播客音频生成完成")
	return state, nil
}

// genPodcastVideo 生成播客视频文件
// cfg: 配置对象（依赖注入）
// data: 播客文本内容
func genPodcastVideo(ctx context.Context, cfg *types.Podcast, data string) (string, error) {
	fileName := time.Now().Format("2006-01-02_15_04_05") + ".mp3"
	f := path.Join(cfg.Dir, fileName)

	_ = os.MkdirAll(cfg.Dir, 0o750)
	err := byte_dance.PodCast(ctx, cfg.ByteDance.AppID, cfg.ByteDance.AccessToken, f, data)
	if err != nil {
		log.WithCtx(ctx).Error(err)
		return "", fmt.Errorf("生成播客音频失败: %w", err)
	}
	log.WithCtx(ctx).Debugf("fileName: %s", f)
	return fileName, nil
}
