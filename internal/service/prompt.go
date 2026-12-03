package service

const promptGenre = 1

// PromptService Prompt 业务服务（Genre=1 的 KeyInfo）
type PromptService struct {
	genreKeyInfoService
}

// NewPromptService 创建 Prompt 服务
func NewPromptService(keyInfo *KeyInfoService) *PromptService {
	return &PromptService{genreKeyInfoService{
		keyInfo: keyInfo,
		genre:   promptGenre,
		errType: errNotPrompt,
	}}
}
