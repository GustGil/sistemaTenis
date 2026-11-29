package queryGenerator

import (
	"encoding/json"
	"log"
	"time"
)

const StageQueryGeneration = "query_generation"

// PipelineEvent representa um evento estruturado de transição ou falha no pipeline,
// compatível com logs estruturados e futuro streaming via SSE.
type PipelineEvent struct {
	Timestamp string `json:"timestamp"`
	Stage     string `json:"stage"`
	SneakerID string `json:"sneaker_id"`
	Status    string `json:"status"`
	BatchID   string `json:"batch_id"`
	Count     int    `json:"count,omitempty"`
	Progress  int    `json:"progress,omitempty"`
	Message   string `json:"message,omitempty"`
	Error     string `json:"error,omitempty"`
}

// EventEmitter define o contrato de emissão de eventos estruturados do pipeline.
type EventEmitter interface {
	Emit(event PipelineEvent)
}

// LogEventEmitter registra eventos estruturados em JSON na saída padrão de log.
type LogEventEmitter struct{}

// Emit serializa e registra o evento de pipeline.
func (LogEventEmitter) Emit(event PipelineEvent) {
	if event.Timestamp == "" {
		event.Timestamp = time.Now().UTC().Format(time.RFC3339)
	}
	if event.Stage == "" {
		event.Stage = StageQueryGeneration
	}
	payload, err := json.Marshal(event)
	if err != nil {
		log.Printf("[PIPELINE][%s] sneaker=%s status=%s err=%s", event.Stage, event.SneakerID, event.Status, event.Error)
		return
	}
	log.Println(string(payload))
}
