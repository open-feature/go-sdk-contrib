package process

import (
	"context"
	"errors"
	"reflect"
	"slices"
	gosync "sync"
	"testing"
	"time"

	"github.com/open-feature/flagd/core/pkg/logger"
	"github.com/open-feature/flagd/core/pkg/sync"
	flagdapi "github.com/open-feature/go-sdk-contrib/tools/flagd-api"
	of "github.com/open-feature/go-sdk/openfeature"
)

// fakeEvaluator is a custom evaluator that records the configurations it is given.
type fakeEvaluator struct {
	MockEvaluator
	mu      gosync.Mutex
	configs []string
	keys    [][]string // changed keys returned by consecutive calls
	err     error
}

var _ flagdapi.Evaluator = &fakeEvaluator{}

func (f *fakeEvaluator) SetFlagsAndGetChangedKeys(flagConfigurationJSON string) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.configs = append(f.configs, flagConfigurationJSON)
	if f.err != nil {
		return nil, f.err
	}
	keys := f.keys[0]
	f.keys = f.keys[1:]
	return keys, nil
}

// codedError carries its flagd error code in an ErrorCode method, see flagdapi.ErrorCode.
type codedError struct{ code string }

func (e codedError) Error() string     { return "evaluation failed" }
func (e codedError) ErrorCode() string { return e.code }

// newTestService builds an in-process service whose sync loop is not started, so processSyncData can be
// driven directly and the emitted events read from the buffered event channel.
func newTestService(t *testing.T, ev flagdapi.Evaluator) *InProcess {
	t.Helper()
	svc := NewInProcessService(Configuration{
		CustomSyncProvider:    NewDoNothingCustomSyncProvider(),
		CustomSyncProviderUri: "test-source",
		Evaluator:             ev,
	})
	svc.setupShutdownInfrastructure()
	t.Cleanup(svc.cancelFunc)
	return svc
}

func nextEvent(t *testing.T, svc *InProcess) of.Event {
	t.Helper()
	select {
	case e := <-svc.events:
		return e
	case <-time.After(time.Second):
		t.Fatal("expected an event, got none")
		return of.Event{}
	}
}

func expectNoEvent(t *testing.T, svc *InProcess) {
	t.Helper()
	select {
	case e := <-svc.events:
		t.Fatalf("expected no event, got %s (%v)", e.EventType, e.FlagChanges)
	default:
	}
}

func TestCustomEvaluatorNilUsesDefault(t *testing.T) {
	svc := NewInProcessService(Configuration{CustomSyncProvider: NewDoNothingCustomSyncProvider()})
	if _, ok := svc.evaluator.(*flagdCoreEvaluator); !ok {
		t.Fatalf("expected default *flagdCoreEvaluator, got %T", svc.evaluator)
	}
}

func TestCustomEvaluatorIsUsed(t *testing.T) {
	ev := &fakeEvaluator{}
	svc := NewInProcessService(Configuration{CustomSyncProvider: NewDoNothingCustomSyncProvider(), Evaluator: ev})
	if svc.evaluator != ev {
		t.Fatalf("expected custom evaluator, got %T", svc.evaluator)
	}
}

func TestCustomEvaluatorChangedKeys(t *testing.T) {
	ev := &fakeEvaluator{keys: [][]string{{"a", "b"}, {}, {"b"}}}
	svc := newTestService(t, ev)
	payloads := []string{`{"flags":{"a":{}}}`, `{"flags":{"b":{}}}`, `{"flags":{"c":{}}}`}

	svc.processSyncData(sync.DataSync{FlagData: payloads[0], Source: "test-source"})
	if e := nextEvent(t, svc); e.EventType != of.ProviderReady {
		t.Fatalf("expected %s, got %s", of.ProviderReady, e.EventType)
	}
	e := nextEvent(t, svc)
	if e.EventType != of.ProviderConfigChange || !reflect.DeepEqual(e.FlagChanges, []string{"a", "b"}) {
		t.Fatalf("expected config change for [a b], got %s %v", e.EventType, e.FlagChanges)
	}

	// no changes reported: no event, like the default evaluator
	svc.processSyncData(sync.DataSync{FlagData: payloads[1], Source: "test-source"})
	expectNoEvent(t, svc)

	svc.processSyncData(sync.DataSync{FlagData: payloads[2], Source: "test-source"})
	e = nextEvent(t, svc)
	if e.EventType != of.ProviderConfigChange || !reflect.DeepEqual(e.FlagChanges, []string{"b"}) {
		t.Fatalf("expected config change for [b], got %s %v", e.EventType, e.FlagChanges)
	}
	expectNoEvent(t, svc)

	if !reflect.DeepEqual(ev.configs, payloads) {
		t.Fatalf("expected the sync payloads' flag data %v, got %v", payloads, ev.configs)
	}
}

func TestCustomEvaluatorSetFlagsErrorEvent(t *testing.T) {
	data := sync.DataSync{FlagData: `not json`, Source: "test-source"}

	// reference: the default evaluator
	defaultSvc := newTestService(t, nil)
	defaultSvc.processSyncData(data)
	defaultEvent := nextEvent(t, defaultSvc)
	if defaultEvent.EventType != of.ProviderError {
		t.Fatalf("expected %s from default evaluator, got %s", of.ProviderError, defaultEvent.EventType)
	}
	expectNoEvent(t, defaultSvc)

	svc := newTestService(t, &fakeEvaluator{err: errors.New("boom")})
	svc.ready = true
	svc.processSyncData(data)
	e := nextEvent(t, svc)
	want := of.Event{
		ProviderName:         providerName,
		EventType:            of.ProviderError,
		ProviderEventDetails: of.ProviderEventDetails{Message: "Error from flag sync boom"},
	}
	if !reflect.DeepEqual(e, want) {
		t.Fatalf("expected %+v, got %+v", want, e)
	}
	if e.ProviderName != defaultEvent.ProviderName || e.EventType != defaultEvent.EventType {
		t.Fatalf("expected the same event as the default evaluator (%+v), got %+v", defaultEvent, e)
	}
	if svc.ready {
		t.Fatal("expected service to be marked not ready")
	}
	expectNoEvent(t, svc)
}

func TestCustomEvaluatorMetadata(t *testing.T) {
	cfg := Configuration{
		CustomSyncProvider: NewDoNothingCustomSyncProvider(),
		Selector:           "my-selector",
		ProviderID:         "my-provider",
	}

	cfg.Evaluator = &fakeEvaluator{MockEvaluator: MockEvaluator{
		value:    true,
		variant:  "on",
		reason:   flagdapi.ReasonTargetingMatch,
		metadata: map[string]any{"flagSetId": "set-1", "team": "x"},
	}}
	res := NewInProcessService(cfg).ResolveBoolean(context.Background(), "flag", false, nil)
	if !res.Value || res.Variant != "on" || res.Reason != of.TargetingMatchReason {
		t.Fatalf("unexpected resolution %+v", res)
	}
	want := of.FlagMetadata{"flagSetId": "set-1", "team": "x", "scope": "my-selector", "providerID": "my-provider"}
	if !reflect.DeepEqual(res.FlagMetadata, want) {
		t.Fatalf("expected metadata %v, got %v", want, res.FlagMetadata)
	}

	// nil metadata from a custom evaluator still gets the service metadata
	cfg.Evaluator = &fakeEvaluator{MockEvaluator: MockEvaluator{value: "v", reason: flagdapi.ReasonStatic}}
	sres := NewInProcessService(cfg).ResolveString(context.Background(), "flag", "", nil)
	want = of.FlagMetadata{"scope": "my-selector", "providerID": "my-provider"}
	if !reflect.DeepEqual(sres.FlagMetadata, want) {
		t.Fatalf("expected metadata %v, got %v", want, sres.FlagMetadata)
	}
}

func TestCustomEvaluatorErrorCodes(t *testing.T) {
	tests := []struct {
		err  error
		want of.ErrorCode
	}{
		{errors.New(flagdapi.ErrorCodeFlagNotFound), of.FlagNotFoundCode},
		{codedError{flagdapi.ErrorCodeFlagNotFound}, of.FlagNotFoundCode},
		{codedError{flagdapi.ErrorCodeTypeMismatch}, of.TypeMismatchCode},
		{codedError{flagdapi.ErrorCodeParseError}, of.ParseErrorCode},
		{codedError{"SOMETHING_ELSE"}, of.GeneralCode},
	}
	for _, tt := range tests {
		svc := NewInProcessService(Configuration{
			CustomSyncProvider: NewDoNothingCustomSyncProvider(),
			Evaluator:          &fakeEvaluator{MockEvaluator: MockEvaluator{value: int64(0), reason: flagdapi.ReasonError, err: tt.err}},
		})
		res := svc.ResolveInt(context.Background(), "flag", 42, nil)
		if res.Value != 42 || res.ResolutionDetail().ErrorCode != tt.want {
			t.Fatalf("%v: expected default value and %s, got %+v", tt.err, tt.want, res)
		}
	}
}

func TestFlagdCoreEvaluator(t *testing.T) {
	ev := newFlagdCoreEvaluator(logger.NewLogger(nil, false), "test-source")

	keys, err := ev.SetFlagsAndGetChangedKeys(`{
		"metadata": {"flagSetId": "set-1", "version": "1"},
		"flags": {
			"a": {"state": "ENABLED", "variants": {"on": true, "off": false}, "defaultVariant": "on"},
			"b": {"state": "ENABLED", "variants": {"on": true, "off": false}, "defaultVariant": "off"}
		}
	}`)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(keys)
	if !reflect.DeepEqual(keys, []string{"a", "b"}) {
		t.Fatalf("expected [a b] to change, got %v", keys)
	}
	if want := map[string]any{"flagSetId": "set-1", "version": "1"}; !reflect.DeepEqual(ev.FlagSetMetadata(), want) {
		t.Fatalf("expected flag set metadata %v, got %v", want, ev.FlagSetMetadata())
	}

	value, variant, reason, metadata, err := ev.ResolveBooleanValue(context.Background(), "a", nil)
	if err != nil || !value || variant != "on" || reason != flagdapi.ReasonStatic || metadata["flagSetId"] != "set-1" {
		t.Fatalf("unexpected resolution %v %v %v %v %v", value, variant, reason, metadata, err)
	}
	if _, _, _, _, err := ev.ResolveBooleanValue(context.Background(), "missing", nil); flagdapi.ErrorCode(err) != flagdapi.ErrorCodeFlagNotFound {
		t.Fatalf("expected %s, got %v", flagdapi.ErrorCodeFlagNotFound, err)
	}

	// b modified, a removed, c added
	keys, err = ev.SetFlagsAndGetChangedKeys(`{"flags": {
		"b": {"state": "ENABLED", "variants": {"on": true, "off": false}, "defaultVariant": "on"},
		"c": {"state": "ENABLED", "variants": {"on": true, "off": false}, "defaultVariant": "on"}
	}}`)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(keys)
	if !reflect.DeepEqual(keys, []string{"a", "b", "c"}) {
		t.Fatalf("expected [a b c] to change, got %v", keys)
	}
	if len(ev.FlagSetMetadata()) != 0 {
		t.Fatalf("expected no flag set metadata, got %v", ev.FlagSetMetadata())
	}

	if err := ev.SetFlags(`not json`); err == nil {
		t.Fatal("expected an error for invalid flag configuration")
	}
}
