package pipeline

import (
	"context"
	"sistemaTenis/internal/queryGenerator"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestController_IdempotentStartStopAndSSESubscribers(t *testing.T) {
	var runs atomic.Int32
	started := make(chan struct{})

	ctrl := NewController(func(ctx context.Context, emit func(queryGenerator.PipelineEvent)) error {
		runs.Add(1)
		close(started)
		emit(queryGenerator.PipelineEvent{Stage: "query_generation", Status: "running"})
		<-ctx.Done()
		return ctx.Err()
	}, nil)

	// Stop quando idle deve ser idempotente.
	stopIdle := ctrl.Stop()
	if !stopIdle.AlreadyStopped || stopIdle.State != StateIdle {
		t.Fatalf("expected idempotent idle stop, got %+v", stopIdle)
	}

	ch, unsub := ctrl.Subscribe()
	if ctrl.SubscriberCount() != 1 {
		t.Fatalf("expected 1 subscriber, got %d", ctrl.SubscriberCount())
	}

	// Start concorrente múltiplas vezes deve iniciar apenas 1 execução.
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctrl.Start(context.Background())
		}()
	}
	wg.Wait()

	<-started
	if runs.Load() != 1 {
		t.Fatalf("expected exactly 1 active runner, got %d", runs.Load())
	}

	// Segundo Start explícito deve sinalizar AlreadyRunning.
	res2 := ctrl.Start(context.Background())
	if !res2.AlreadyRunning {
		t.Fatalf("expected AlreadyRunning=true on duplicate Start, got %+v", res2)
	}

	// Deve receber eventos no canal SSE.
	select {
	case <-ch:
	case <-time.After(time.Second):
		t.Fatal("expected event on SSE subscriber channel")
	}

	stopRes := ctrl.Stop()
	if stopRes.AlreadyStopped {
		t.Fatalf("expected AlreadyStopped=false when running, got %+v", stopRes)
	}

	// Aguarda retorno para idle.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if ctrl.Status().State == StateIdle {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if ctrl.Status().State != StateIdle {
		t.Fatalf("expected controller back to idle, got %+v", ctrl.Status())
	}

	// Unsubscribe deve limpar o assinante sem vazar recursos (e ser idempotente).
	unsub()
	unsub()
	if ctrl.SubscriberCount() != 0 {
		t.Fatalf("expected 0 subscribers after unsubscribe, got %d", ctrl.SubscriberCount())
	}
}
