package flagd

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	isync "github.com/open-feature/flagd/core/pkg/sync"
	of "github.com/open-feature/go-sdk/openfeature"
)

const oneFlag = `{"flags":{"f":{"state":"ENABLED","variants":{"on":true,"off":false},"defaultVariant":"on"}}}`

// blockedSync is a sync provider whose Init does not return until release is
// closed; its Sync sends one flag configuration, like a real sync source.
type blockedSync struct {
	entered, release chan struct{}
	syncs            atomic.Int32
}

func (b *blockedSync) Init(context.Context) error { close(b.entered); <-b.release; return nil }
func (b *blockedSync) IsReady() bool              { return true }
func (b *blockedSync) Sync(_ context.Context, ch chan<- isync.DataSync) error {
	b.syncs.Add(1)
	ch <- isync.DataSync{FlagData: oneFlag, Source: "blocked"}
	return nil
}
func (b *blockedSync) ReSync(context.Context, chan<- isync.DataSync) error { return nil }

// initDoneService closes initDone when the wrapped service's Init returns.
type initDoneService struct {
	IService
	initDone chan struct{}
}

func (s *initDoneService) Init() error {
	defer close(s.initDone)
	return s.IService.Init()
}

// TestShutdownDuringAnAbandonedInit shuts the provider down while the service
// Init that Provider.Init gave up on at its deadline is still in the sync
// provider's Init; once that returns, the service must not start syncing.
func TestShutdownDuringAnAbandonedInit(t *testing.T) {
	blocked := &blockedSync{entered: make(chan struct{}), release: make(chan struct{})}
	p, err := NewProvider(WithInProcessResolver(), WithCustomSyncProviderAndUri(blocked, "blocked"), WithDeadline(10))
	if err != nil {
		t.Fatal(err)
	}
	service := &initDoneService{IService: p.service, initDone: make(chan struct{})}
	p.service = service

	_ = p.Init(of.EvaluationContext{}) // fails at the deadline; service.Init is still blocked in blocked.Init
	<-blocked.entered
	p.Shutdown()
	close(blocked.release) // service.Init continues

	select {
	case <-service.initDone:
	case <-time.After(2 * time.Second):
		t.Fatalf("the abandoned service Init did not return after Shutdown; Sync was started %d times", blocked.syncs.Load())
	}
	if n := blocked.syncs.Load(); n != 0 {
		t.Fatalf("Sync was started %d times after Shutdown", n)
	}
}
