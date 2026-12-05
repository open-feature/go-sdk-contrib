package process

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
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
