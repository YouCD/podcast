package weekday_month

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"podcast/internal/ai/common"
	"podcast/pkg/types"

	"github.com/cloudwego/eino-ext/libs/acl/openai"
	"github.com/youcd/toolkit/log"
)

var (
	errNoContent    = errors.New("no content")
	errFormatTpl    = errors.New("格式化分析模板失败")
	errRunAnalysis  = errors.New("运行分析模型失败")
	errUserQueryNil = errors.New("userQuery is nil")
)

func analysis(ctx context.Context, state *graphState) (*graphState, error) {
	var contentAll strings.Builder
	if len(state.contents) == 0 {
		return state, errNoContent
	}
	for _, i2 := range state.contents {
		fmt.Fprintf(&contentAll, "%s", i2.FmtStr())
	}

	msgName, err := newAnalysisTemplate(ctx, state.userQueryRaw).Format(ctx, map[string]any{
		"date":      time.Now(),
		"userQuery": state.userQueryStr,
		"content":   contentAll.String(),
	})
	if err != nil {
		return state, fmt.Errorf("%w: %w", errFormatTpl, err)
	}
	Content, llmInfo, err := common.RunModelGenerate(ctx, state.llmInfo, "analysis", msgName, openai.ChatCompletionResponseFormatTypeJSONObject, 5, 0, true)
	if err != nil {
		return state, fmt.Errorf("%w: %w", errRunAnalysis, err)
	}

	var q types.LLMReport
	err = json.Unmarshal([]byte(Content), &q)
	if err != nil {
		log.WithCtx(ctx).Errorw("analysis", "provider", llmInfo, "Content", Content, "err", err)
		return nil, fmt.Errorf("json unmarshal error: %w", err)
	}
	state.llmResult = q.LLMResult
	return state, nil
}
