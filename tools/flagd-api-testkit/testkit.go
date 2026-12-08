// Package testkit is a conformance suite for flagdapi.Evaluator implementations, the Go counterpart of the
// Java flagd-api-testkit module. It runs the flagd testbed's evaluator Gherkin features, bundled with this
// module, against an evaluator:
//
//	func TestConformance(t *testing.T) {
//		testkit.Run(t, func(flagsJSON string) (testkit.Evaluator, error) {
//			e := myevaluator.New()
//			return e, e.SetFlags(flagsJSON)
//		})
//	}
//
// Experimental: this API may change in future versions.
package testkit

import (
	"embed"
	"io/fs"
	"strings"
	"testing"

	"github.com/cucumber/godog"
	flagdapi "github.com/open-feature/go-sdk-contrib/tools/flagd-api"
)

// TestbedVersion is the flagd testbed release the bundled features and flags are taken from.
const TestbedVersion = "v3.11.0"

//go:embed features/*.feature
var features embed.FS

//go:embed flags/testkit-flags.json
var testkitFlags string

// Evaluator is the interface under test, flagdapi.Evaluator.
type Evaluator = flagdapi.Evaluator

// EvaluatorFactory creates an evaluator loaded with the given flag configuration JSON, the counterpart of the
// Java testkit's EvaluatorFactory.create. It is called once per scenario.
type EvaluatorFactory func(flagsJSON string) (Evaluator, error)

// Option configures Run.
type Option func(*options)

type options struct {
	excludedTags []string
}

// WithExcludedTags skips the scenarios with any of the given tags (with or without the leading "@"), like
// JUnit's @ExcludeTags on a Java testkit subclass.
func WithExcludedTags(tags ...string) Option {
	return func(o *options) {
		o.excludedTags = append(o.excludedTags, tags...)
	}
}

// Flags returns the bundled flag configuration JSON that Run passes to the factory.
func Flags() string {
	return testkitFlags
}

// Features returns the bundled Gherkin features.
func Features() fs.FS {
	sub, err := fs.Sub(features, "features")
	if err != nil {
		panic(err)
	}
	return sub
}

// Run runs the bundled evaluator features against the evaluators created by newEvaluator. Every scenario
// becomes a subtest of t.
func Run(t *testing.T, newEvaluator EvaluatorFactory, opts ...Option) {
	t.Helper()
	o := options{}
	for _, opt := range opts {
		opt(&o)
	}

	suite := godog.TestSuite{
		Name: "flagd-api-testkit",
		ScenarioInitializer: func(sc *godog.ScenarioContext) {
			initializeScenario(sc, newEvaluator)
		},
		Options: &godog.Options{
			Format:   "pretty",
			FS:       Features(),
			Paths:    []string{"."},
			Tags:     tagExpression(o.excludedTags),
			TestingT: t,
			Strict:   true,
		},
	}
	if status := suite.Run(); status != 0 {
		t.Fatalf("flagd-api-testkit failed with status %d", status)
	}
}

func tagExpression(excluded []string) string {
	expressions := make([]string, 0, len(excluded))
	for _, tag := range excluded {
		expressions = append(expressions, "~@"+strings.TrimPrefix(tag, "@"))
	}
	return strings.Join(expressions, " && ")
}
