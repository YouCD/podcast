package workflow

import (
	"errors"
)

var (
	ErrNotLLMResult        = errors.New("not llm result")
	ErrRSSSourceNotContent = errors.New("rss source not content")
)
