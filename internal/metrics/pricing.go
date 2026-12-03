package metrics

import (
	"net/url"
	"strings"
)

// ModelPrice define o custo em USD por 1 milhão de tokens de entrada e saída.
type ModelPrice struct {
	InputPer1M  float64
	OutputPer1M float64
}

var defaultModelPrices = map[string]ModelPrice{
	"gemini-2.5-flash":       {InputPer1M: 0.15, OutputPer1M: 0.60},
	"gemini-2.5-flash-lite":  {InputPer1M: 0.10, OutputPer1M: 0.40},
	"gemini-2.0-flash":       {InputPer1M: 0.10, OutputPer1M: 0.40},
	"gemini-2.0-flash-lite":  {InputPer1M: 0.075, OutputPer1M: 0.30},
	"gemini-3.1-pro-preview": {InputPer1M: 1.25, OutputPer1M: 10.00},
	"gemini-embedding-001":   {InputPer1M: 0.15, OutputPer1M: 0.00},
}

var fallbackModelPrice = ModelPrice{InputPer1M: 0.15, OutputPer1M: 0.60}

// EstimateLLMCostUSD calcula o custo estimado em USD para um par de tokens de entrada/saída.
func EstimateLLMCostUSD(model string, promptTokens, completionTokens int64) float64 {
	if promptTokens <= 0 && completionTokens <= 0 {
		return 0
	}
	key := strings.ToLower(strings.TrimSpace(model))
	price, ok := defaultModelPrices[key]
	if !ok {
		price = fallbackModelPrice
	}

	var cost float64
	if promptTokens > 0 {
		cost += (float64(promptTokens) / 1_000_000.0) * price.InputPer1M
	}
	if completionTokens > 0 {
		cost += (float64(completionTokens) / 1_000_000.0) * price.OutputPer1M
	}
	return cost
}

// NormalizeSourceDomain normaliza uma URL para seu domínio em minúsculas sem prefixo www.
// Retorna "unknown" quando vazia ou inválida, evitando explosão de cardinalidade no Prometheus.
func NormalizeSourceDomain(rawURL string) string {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return "unknown"
	}
	if !strings.Contains(trimmed, "://") {
		trimmed = "https://" + trimmed
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return "unknown"
	}
	host := strings.ToLower(strings.TrimSpace(parsed.Hostname()))
	host = strings.TrimPrefix(host, "www.")
	if host == "" {
		return "unknown"
	}
	return host
}
