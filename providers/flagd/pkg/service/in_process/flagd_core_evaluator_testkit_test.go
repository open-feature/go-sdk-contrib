package process

import (
	"testing"

	"github.com/open-feature/flagd/core/pkg/logger"
	testkit "github.com/open-feature/go-sdk-contrib/tools/flagd-api-testkit"
)

// TestFlagdCoreEvaluatorTestkit runs the flagd-api testkit against the default, flagd/core-backed evaluator,
// like the Java FlagdCoreEvaluatorTest.
func TestFlagdCoreEvaluatorTestkit(t *testing.T) {
	testkit.Run(t, func(flagsJSON string) (testkit.Evaluator, error) {
		evaluator := newFlagdCoreEvaluator(logger.NewLogger(nil, false), "testkit")
		return evaluator, evaluator.SetFlags(flagsJSON)
	},
		// flagd/core implements neither the legacy (v1) nor the pre-cbor (v2) fractional bucketing, see e2e/inprocess_test.go
		testkit.WithExcludedTags("fractional-v1", "fractional-v2"),
	)
}
