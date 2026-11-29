package pipeline

import (
	"context"
	"errors"
	"sistemaTenis/internal/queryGenerator"
	"sync"
	"time"
)

const (
	StateIdle     = "idle"
	StateRunning  = "running"
	StateStopping = "stopping"
)

// RunFunc representa a execução assíncrona controlada do pipeline.
type RunFunc func(ctx context.Context, emit func(queryGenerator.PipelineEvent)) error

// StatusSnapshot descreve o estado atual do controlador do pipeline.
type StatusSnapshot struct {
	State     string     `json:"state"`
	StartedAt *time.Time `json:"started_at,omitempty"`
	LastError string     `json:"last_error,omitempty"`
}

// StartResult indica o resultado idempotente do comando start.
type StartResult struct {
	State          string `json:"state"`
	AlreadyRunning bool   `json:"already_running"`
}

// StopResult indica o resultado idempotente do comando stop.
type StopResult struct {
	State          string `json:"state"`
	AlreadyStopped bool   `json:"already_stopped"`
}

// Controller gerencia o ciclo de vida exclusivo (start/stop) e o broadcast SSE de eventos.
type Controller struct {
	mu          sync.RWMutex
	state       string
	startedAt   *time.Time
	lastError   string
	cancel      context.CancelFunc
	runner      RunFunc
	emitter     queryGenerator.EventEmitter
	subscribers map[chan queryGenerator.PipelineEvent]struct{}
}

// NewController cria um controlador idempotente para o pipeline.
func NewController(runner RunFunc, emitter queryGenerator.EventEmitter) *Controller {
	if emitter == nil {
		emitter = queryGenerator.LogEventEmitter{}
	}
	return &Controller{
		state:       StateIdle,
		runner:      runner,
		emitter:     emitter,
		subscribers: make(map[chan queryGenerator.PipelineEvent]struct{}),
	}
}

// Start inicia o pipeline em goroutine isolada caso esteja idle; chamadas repetidas são idempotentes.
func (c *Controller) Start(parentCtx context.Context) StartResult {
	if parentCtx == nil {
		parentCtx = context.Background()
	}

	c.mu.Lock()
	if c.state == StateRunning || c.state == StateStopping {
		state := c.state
		c.mu.Unlock()
		return StartResult{State: state, AlreadyRunning: true}
	}

	runCtx, cancel := context.WithCancel(parentCtx)
	now := time.Now().UTC()
	c.state = StateRunning
	c.startedAt = &now
	c.lastError = ""
	c.cancel = cancel
	runner := c.runner
	c.mu.Unlock()

	c.Emit(queryGenerator.PipelineEvent{
		Stage:  "pipeline",
		Status: StateRunning,
	})

	go func() {
		defer cancel()
		var err error
		if runner != nil {
			err = runner(runCtx, c.Emit)
		}

		c.mu.Lock()
		c.state = StateIdle
		c.cancel = nil
		if err != nil && !errors.Is(err, context.Canceled) {
			c.lastError = err.Error()
		}
		c.mu.Unlock()

		status := StateIdle
		errMsg := ""
		if err != nil && !errors.Is(err, context.Canceled) {
			status = "failed"
			errMsg = err.Error()
		}
		c.Emit(queryGenerator.PipelineEvent{
			Stage:  "pipeline",
			Status: status,
			Error:  errMsg,
		})
	}()

	return StartResult{State: StateRunning, AlreadyRunning: false}
}

// Stop solicita cancelamento gracioso do pipeline; se já estiver idle, retorna sucesso idempotente.
func (c *Controller) Stop() StopResult {
	c.mu.Lock()
	if c.state == StateIdle {
		c.mu.Unlock()
		return StopResult{State: StateIdle, AlreadyStopped: true}
	}

	cancel := c.cancel
	c.state = StateStopping
	c.mu.Unlock()

	if cancel != nil {
		cancel()
	}

	c.Emit(queryGenerator.PipelineEvent{
		Stage:  "pipeline",
		Status: StateStopping,
	})

	return StopResult{State: StateStopping, AlreadyStopped: false}
}

// Status retorna um retrato seguro do estado atual do pipeline.
func (c *Controller) Status() StatusSnapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()

	var startedCopy *time.Time
	if c.startedAt != nil {
		t := *c.startedAt
		startedCopy = &t
	}
	return StatusSnapshot{
		State:     c.state,
		StartedAt: startedCopy,
		LastError: c.lastError,
	}
}

// Subscribe registra um consumidor SSE e retorna o canal de eventos e função idempotente de cancelamento.
func (c *Controller) Subscribe() (<-chan queryGenerator.PipelineEvent, func()) {
	ch := make(chan queryGenerator.PipelineEvent, 32)

	c.mu.Lock()
	c.subscribers[ch] = struct{}{}
	c.mu.Unlock()

	var once sync.Once
	unsubscribe := func() {
		once.Do(func() {
			c.mu.Lock()
			delete(c.subscribers, ch)
			close(ch)
			c.mu.Unlock()
		})
	}
	return ch, unsubscribe
}

// SubscriberCount retorna o número de assinantes SSE ativos.
func (c *Controller) SubscriberCount() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.subscribers)
}

// Emit registra o evento estruturado e o transmite sem bloqueio aos assinantes SSE ativos.
func (c *Controller) Emit(event queryGenerator.PipelineEvent) {
	if event.Timestamp == "" {
		event.Timestamp = time.Now().UTC().Format(time.RFC3339)
	}
	if c.emitter != nil {
		c.emitter.Emit(event)
	}

	c.mu.RLock()
	defer c.mu.RUnlock()
	for ch := range c.subscribers {
		select {
		case ch <- event:
		default:
		}
	}
}
