package metrics

import (
	"net/http"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Registry centraliza todas as métricas Prometheus da plataforma TRAINKI®.
type Registry struct {
	prom *prometheus.Registry

	HTTPRequestsTotal          *prometheus.CounterVec
	HTTPRequestDurationSeconds *prometheus.HistogramVec

	RAGStageDurationSeconds   *prometheus.HistogramVec
	RAGAdherencePercentage    prometheus.Histogram
	ChatGuardrailTriggersTotal *prometheus.CounterVec
	ChatFeedbackTotal         *prometheus.CounterVec

	LLMTokensTotal           *prometheus.CounterVec
	LLMEstimatedCostUSDTotal *prometheus.CounterVec

	ScraperItemsTotal      *prometheus.CounterVec
	ScraperDurationSeconds *prometheus.HistogramVec
	ScraperErrorsTotal     *prometheus.CounterVec
	ModalitySearchesTotal  *prometheus.CounterVec
}

var (
	defaultOnce sync.Once
	defaultReg  *Registry
)

// Default retorna a instância singleton padrão do registro de métricas da aplicação.
func Default() *Registry {
	defaultOnce.Do(func() {
		defaultReg = NewRegistry()
	})
	return defaultReg
}

// NewRegistry cria um novo registro Prometheus isolado com coletores Go/Process e métricas trainki_*.
func NewRegistry() *Registry {
	prom := prometheus.NewRegistry()
	prom.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	r := &Registry{
		prom: prom,
		HTTPRequestsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trainki_http_requests_total",
			Help: "Total de requisições HTTP recebidas pela API.",
		}, []string{"method", "route", "status_code"}),
		HTTPRequestDurationSeconds: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "trainki_http_request_duration_seconds",
			Help:    "Latência das requisições HTTP em segundos.",
			Buckets: prometheus.DefBuckets,
		}, []string{"method", "route"}),
		RAGStageDurationSeconds: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "trainki_rag_stage_duration_seconds",
			Help:    "Duração isolada por etapa do fluxo RAG em segundos.",
			Buckets: []float64{0.01, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
		}, []string{"stage"}),
		RAGAdherencePercentage: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "trainki_rag_adherence_percentage",
			Help:    "Distribuição das porcentagens de aderência retornadas pelo motor RAG.",
			Buckets: []float64{50, 60, 70, 78, 85, 90, 95, 100},
		}),
		ChatGuardrailTriggersTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trainki_chat_guardrail_triggers_total",
			Help: "Total de acionamentos de guardrail por falta de evidência ou similaridade insuficiente.",
		}, []string{"reason"}),
		ChatFeedbackTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trainki_chat_feedback_total",
			Help: "Feedback dos usuários nas respostas do chat (POSITIVE / NEGATIVE).",
		}, []string{"feedback"}),
		LLMTokensTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trainki_llm_tokens_total",
			Help: "Total de tokens consumidos pelo provedor LLM.",
		}, []string{"model", "token_type"}),
		LLMEstimatedCostUSDTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trainki_llm_estimated_cost_usd_total",
			Help: "Custo estimado acumulado em USD por modelo LLM.",
		}, []string{"model"}),
		ScraperItemsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trainki_scraper_items_total",
			Help: "Volume de itens processados pelo pipeline de coleta e validação.",
		}, []string{"status", "source"}),
		ScraperDurationSeconds: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "trainki_scraper_duration_seconds",
			Help:    "Duração da raspagem de fontes externas em segundos.",
			Buckets: []float64{0.1, 0.5, 1, 2.5, 5, 10, 20, 40},
		}, []string{"source"}),
		ScraperErrorsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trainki_scraper_errors_total",
			Help: "Total de erros e timeouts durante raspagem de fontes externas.",
		}, []string{"source", "error_type"}),
		ModalitySearchesTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trainki_modality_searches_total",
			Help: "Contagem de buscas realizadas por modalidade esportiva no catálogo.",
		}, []string{"modality"}),
	}

	prom.MustRegister(
		r.HTTPRequestsTotal,
		r.HTTPRequestDurationSeconds,
		r.RAGStageDurationSeconds,
		r.RAGAdherencePercentage,
		r.ChatGuardrailTriggersTotal,
		r.ChatFeedbackTotal,
		r.LLMTokensTotal,
		r.LLMEstimatedCostUSDTotal,
		r.ScraperItemsTotal,
		r.ScraperDurationSeconds,
		r.ScraperErrorsTotal,
		r.ModalitySearchesTotal,
	)

	return r
}

// Handler retorna o http.Handler Prometheus associado a este registro.
func (r *Registry) Handler() http.Handler {
	return promhttp.HandlerFor(r.prom, promhttp.HandlerOpts{})
}

// Gatherer expõe o Gatherer Prometheus para inspeção em testes.
func (r *Registry) Gatherer() prometheus.Gatherer {
	return r.prom
}

// ObserveRAGStage registra a duração de uma etapa do pipeline RAG.
func (r *Registry) ObserveRAGStage(stage string, d time.Duration) {
	if r == nil || stage == "" {
		return
	}
	r.RAGStageDurationSeconds.WithLabelValues(stage).Observe(d.Seconds())
}

// ObserveAdherence registra uma porcentagem de aderência (0-100) retornada pelo RAG.
func (r *Registry) ObserveAdherence(pct int) {
	if r == nil || pct <= 0 {
		return
	}
	r.RAGAdherencePercentage.Observe(float64(pct))
}

// IncGuardrailTrigger incrementa o contador de bloqueios por guardrail.
func (r *Registry) IncGuardrailTrigger(reason string) {
	if r == nil {
		return
	}
	if reason == "" {
		reason = "unknown"
	}
	r.ChatGuardrailTriggersTotal.WithLabelValues(reason).Inc()
}

// IncChatFeedback incrementa o contador de feedback do chat (POSITIVE / NEGATIVE).
func (r *Registry) IncChatFeedback(feedback string) {
	if r == nil || feedback == "" {
		return
	}
	r.ChatFeedbackTotal.WithLabelValues(feedback).Inc()
}

// RecordLLMUsage registra tokens de entrada/saída e o custo estimado em USD para o modelo informado.
func (r *Registry) RecordLLMUsage(model string, promptTokens, completionTokens int64) {
	if r == nil {
		return
	}
	if model == "" {
		model = "unknown"
	}
	if promptTokens > 0 {
		r.LLMTokensTotal.WithLabelValues(model, "prompt").Add(float64(promptTokens))
	}
	if completionTokens > 0 {
		r.LLMTokensTotal.WithLabelValues(model, "completion").Add(float64(completionTokens))
	}
	if cost := EstimateLLMCostUSD(model, promptTokens, completionTokens); cost > 0 {
		r.LLMEstimatedCostUSDTotal.WithLabelValues(model).Add(cost)
	}
}

// IncScraperItem registra o desfecho de um item processado pelo coletor/validador.
func (r *Registry) IncScraperItem(status, rawSourceURL string) {
	if r == nil || status == "" {
		return
	}
	r.ScraperItemsTotal.WithLabelValues(status, NormalizeSourceDomain(rawSourceURL)).Inc()
}

// ObserveScraperDuration registra o tempo de raspagem para uma fonte externa.
func (r *Registry) ObserveScraperDuration(rawSourceURL string, d time.Duration) {
	if r == nil {
		return
	}
	r.ScraperDurationSeconds.WithLabelValues(NormalizeSourceDomain(rawSourceURL)).Observe(d.Seconds())
}

// IncScraperError registra uma falha de raspagem categorizada por domínio e tipo.
func (r *Registry) IncScraperError(rawSourceURL, errorType string) {
	if r == nil {
		return
	}
	if errorType == "" {
		errorType = "unknown"
	}
	r.ScraperErrorsTotal.WithLabelValues(NormalizeSourceDomain(rawSourceURL), errorType).Inc()
}

// IncModalitySearch registra uma busca filtrada por modalidade no catálogo.
func (r *Registry) IncModalitySearch(modality string) {
	if r == nil || modality == "" {
		return
	}
	r.ModalitySearchesTotal.WithLabelValues(modality).Inc()
}
