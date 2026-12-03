package service

const templateGenre = 2

// TemplateService Template 业务服务（Genre=2 的 KeyInfo）
type TemplateService struct {
	genreKeyInfoService
}

// NewTemplateService 创建 Template 服务
func NewTemplateService(keyInfo *KeyInfoService) *TemplateService {
	return &TemplateService{genreKeyInfoService{
		keyInfo: keyInfo,
		genre:   templateGenre,
		errType: errNotTemplate,
	}}
}
