package flagd

import (
	"context"
	"sync/atomic"
	"testing"
	"testing/synctest"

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

// TestShutdownDuringAnAbandonedInit shuts the provider down while the service
// Init that Provider.Init gave up on at its deadline is still in the sync
// provider's Init; once that returns, the service must not start syncing.
func TestShutdownDuringAnAbandonedInit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		blocked := &blockedSync{entered: make(chan struct{}), release: make(chan struct{})}
		p, err := NewProvider(WithInProcessResolver(), WithCustomSyncProviderAndUri(blocked, "blocked"), WithDeadline(10))
		if err != nil {
			t.Fatal(err)
		}

		_ = p.Init(of.EvaluationContext{}) // fails at the deadline; service.Init is still blocked in blocked.Init
		<-blocked.entered
		p.Shutdown()
		close(blocked.release) // service.Init continues

		// Wait until the late Init and every goroutine it started have finished or block.
		synctest.Wait()
		if n := blocked.syncs.Load(); n != 0 {
			t.Fatalf("Sync was started %d times after Shutdown", n)
		}
	})
}
