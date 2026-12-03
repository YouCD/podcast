package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"podcast/config"

	"podcast/pkg/types"

	"github.com/cloudwego/eino-ext/components/model/qwen"
	"github.com/cloudwego/eino/schema"
)

func ConversationTitle(ctx context.Context, llm *types.LLMInfo, msg []*types.MessageInfo) (string, error) {
	enableThinking := false // 对话标题生成短任务，关闭深度思考提速
	chatModel, err := qwen.NewChatModel(ctx, &qwen.ChatModelConfig{
		BaseURL:        llm.BaseURL,
		APIKey:         llm.ApiKey,
		Model:          llm.Model,
		EnableThinking: &enableThinking,
	})
	if err != nil {
		return "", fmt.Errorf("NewChatModel error: %w", err)
	}
	marshal, err := json.Marshal(msg)
	if err != nil {
		return "", fmt.Errorf("json.Marshal error: %w", err)
	}
	resp, err := chatModel.Generate(ctx, []*schema.Message{
		schema.UserMessage(fmt.Sprintf(PromptConversationTitle, string(marshal))),
	}, qwen.WithExtraHeader(config.GetUA()))
	if err != nil {
		return "", fmt.Errorf("generate error: %w", err)
	}

	return strings.TrimSpace(resp.Content), nil
}
