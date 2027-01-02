package process

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	isync "github.com/open-feature/flagd/core/pkg/sync"
	of "github.com/open-feature/go-sdk/openfeature"
)

func TestInProcessServiceShutdownCleansUpGoroutines(t *testing.T) {
	checkGoroutineLeaks(t)

	flagFile := "config.json"
	offlinePath := filepath.Join(t.TempDir(), flagFile)
	if err := os.WriteFile(offlinePath, []byte(flagRsp), 0644); err != nil {
		t.Fatal(err)
	}
	service := NewInProcessService(Configuration{OfflineFlagSource: offlinePath})
	if err := service.Init(); err != nil {
		t.Fatal(err)
	}

	// Wait for provider to be ready.
	channel := service.EventChannel()
	select {
	case event := <-channel:
		if event.EventType != of.ProviderReady {
			t.Fatalf("Provider initialization failed. Got event type %s with message %s", event.EventType, event.Message)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Provider initialization did not complete within acceptable timeframe")
	}

	// Service is ready - now shut down.
	service.Shutdown()
}

func TestInProcessServiceImmediateShutdownCleansUpGoroutines(t *testing.T) {
	checkGoroutineLeaks(t)

	flagFile := "config.json"
	offlinePath := filepath.Join(t.TempDir(), flagFile)
	if err := os.WriteFile(offlinePath, []byte(flagRsp), 0644); err != nil {
		t.Fatal(err)
	}
	service := NewInProcessService(Configuration{OfflineFlagSource: offlinePath})
	if err := service.Init(); err != nil {
		t.Fatal(err)
	}

	// Immediately shut down - don't wait for the provider to be ready.
	service.Shutdown()
}

func TestInProcessServiceShutdownBeforeInitCompletesReleasesInit(t *testing.T) {
	checkGoroutineLeaks(t)

	m := &mockSync{
		events:   make(chan SyncEvent),
		dataChan: make(chan chan<- isync.DataSync, 1),
	}
	service := NewInProcessService(Configuration{
		CustomSyncProvider:    m,
		CustomSyncProviderUri: "test-source",
	})

	initDone := make(chan error, 1)
	go func() {
		initDone <- service.Init()
	}()

	// Sync never sends data, so Init cannot complete on its own.
	select {
	case <-m.dataChan:
	case err := <-initDone:
		t.Fatalf("Init returned before Sync started: %v", err)
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for Sync to be called")
	}

	service.Shutdown()

	select {
	case err := <-initDone:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("expected Init to return context.Canceled, got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Init did not return after Shutdown")
	}
}

// blockingInitSync is a sync provider whose Init does not return until release
// is closed. It counts its Sync and Shutdown calls.
type blockingInitSync struct {
	entered, release chan struct{}
	syncs, shutdowns atomic.Int32
}

func (b *blockingInitSync) Init(context.Context) error { close(b.entered); <-b.release; return nil }
func (b *blockingInitSync) IsReady() bool              { return true }
func (b *blockingInitSync) Sync(ctx context.Context, _ chan<- isync.DataSync) error {
	b.syncs.Add(1)
	<-ctx.Done()
	return nil
}
func (b *blockingInitSync) ReSync(context.Context, chan<- isync.DataSync) error { return nil }
func (b *blockingInitSync) Shutdown() error                                     { b.shutdowns.Add(1); return nil }

// A Shutdown while Init is still in the sync provider's Init, as after
// Provider.Init gave up at its deadline, keeps that Init from starting the sync,
// and that Init closes the sync provider it initialized.
func TestInProcessServiceShutdownDuringSyncProviderInit(t *testing.T) {
	checkGoroutineLeaks(t)

	syncProvider := &blockingInitSync{entered: make(chan struct{}), release: make(chan struct{})}
	service := NewInProcessService(Configuration{CustomSyncProvider: syncProvider, CustomSyncProviderUri: "test-source"})

	initErr := make(chan error, 1)
	go func() { initErr <- service.Init() }()
	<-syncProvider.entered

	service.Shutdown()
	close(syncProvider.release)

	select {
	case err := <-initErr:
		if !errors.Is(err, errServiceShutDown) {
			t.Fatalf("Init returned %v, want %v", err, errServiceShutDown)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Init did not return after Shutdown")
	}
	if n := syncProvider.syncs.Load(); n != 0 {
		t.Fatalf("Sync was started %d times after Shutdown", n)
	}
	if n := syncProvider.shutdowns.Load(); n != 1 {
		t.Fatalf("the sync provider was shut down %d times, want 1", n)
	}
}

func TestInProcessServiceInitAfterShutdown(t *testing.T) {
	service := NewInProcessService(Configuration{CustomSyncProvider: NewDoNothingCustomSyncProvider()})
	service.Shutdown()

	initErr := make(chan error, 1)
	go func() { initErr <- service.Init() }()
	select {
	case err := <-initErr:
		if !errors.Is(err, errServiceShutDown) {
			t.Fatalf("Init after Shutdown returned %v, want %v", err, errServiceShutDown)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Init after Shutdown did not return")
	}
}

// At the end of the test, if no other failures have occurred, check for
// goroutine leaks, and fail the test if any were found. Goroutines that are
// already exiting (e.g. ones not tracked by Shutdown's WaitGroup) get a short
// grace period before they count as leaked.
func checkGoroutineLeaks(t *testing.T) {
	startingGoroutineCount := runtime.NumGoroutine()
	t.Cleanup(func() {
		if t.Failed() {
			return
		}
		deadline := time.Now().Add(time.Second)
		numGoroutinesAfter := runtime.NumGoroutine()
		for numGoroutinesAfter > startingGoroutineCount && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
			numGoroutinesAfter = runtime.NumGoroutine()
		}
		if numGoroutinesAfter > startingGoroutineCount {
			buf := make([]byte, 1<<20)
			stacklen := runtime.Stack(buf, true)
			t.Errorf("Goroutines leaked: %d goroutines before, %d goroutines after", startingGoroutineCount, numGoroutinesAfter)
			fmt.Fprintf(os.Stderr, "%s\n", buf[:stacklen])
		}
	})
}
