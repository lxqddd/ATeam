package api

import "errors"

var ErrNoModel = errors.New("no enabled model")

type ProviderTestResult struct {
	Success   bool   `json:"success"`
	LatencyMS int64  `json:"latencyMs"`
	Model     string `json:"model"`
	Reply     string `json:"reply,omitempty"`
	Error     string `json:"error,omitempty"`
}

type ModelInfo struct {
	ID            string             `json:"id"`
	Name          string             `json:"name"`
	Provider      string             `json:"provider"`
	ContextWindow int                `json:"contextWindow"`
	MaxTokens     int                `json:"maxTokens"`
	Reasoning     bool               `json:"reasoning"`
	Input         []string           `json:"input"`
	Cost          map[string]float64 `json:"cost"`
}
