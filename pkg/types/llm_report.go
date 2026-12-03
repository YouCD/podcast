package types

//nolint:tagliatelle // 字段命名与 LLM 输出的 JSON 键保持一致
type LLMReport struct {
	LLMResult string `json:"llm_result"`
}
