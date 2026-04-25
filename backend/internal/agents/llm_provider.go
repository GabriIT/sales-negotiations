package agents

import "errors"

type OllamaProvider struct {
	BaseURL string
	Model   string
}

func (p OllamaProvider) Enhance(_ string, source string) (string, error) {
	if p.BaseURL == "" || p.Model == "" {
		return source, errors.New("ollama provider is not configured")
	}
	return source, nil
}
