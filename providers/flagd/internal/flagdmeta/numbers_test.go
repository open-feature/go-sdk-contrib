package flagdmeta

import (
	"math"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestWholeNumbers(t *testing.T) {
	for name, tc := range map[string]struct{ in, want any }{
		"whole":                 {1.0, int64(1)},
		"zero":                  {0.0, int64(0)},
		"negative zero":         {math.Copysign(0, -1), int64(0)},
		"negative":              {-7.0, int64(-7)},
		"fraction":              {1.5, 1.5},
		"negative fraction":     {-0.5, -0.5},
		"beyond 2^53":           {float64(1 << 60), int64(1 << 60)},
		"beyond 2^53 negative":  {float64(-(1 << 60)), int64(-(1 << 60))},
		"the lowest int64":      {float64(math.MinInt64), int64(math.MinInt64)},
		"the highest that fits": {math.Nextafter(math.MaxInt64, 0), int64(math.Nextafter(math.MaxInt64, 0))},
		"2^63":                  {float64(math.MaxInt64), float64(math.MaxInt64)},
		"below the lowest":      {math.Nextafter(math.MinInt64, math.Inf(-1)), math.Nextafter(math.MinInt64, math.Inf(-1))},
		"beyond int64":          {1e300, 1e300},
		"infinite":              {math.Inf(1), math.Inf(1)},
		"a string of a number":  {"1", "1"},
		"a boolean":             {true, true},
		"already an int64":      {int64(3), int64(3)},
	} {
		got := WholeNumbers(map[string]any{"key": tc.in})
		if diff := cmp.Diff(map[string]any{"key": tc.want}, got); diff != "" {
			t.Errorf("%s (-want +got):\n%s", name, diff)
		}
	}

	if got, ok := WholeNumbers(map[string]any{"key": math.NaN()})["key"].(float64); !ok || !math.IsNaN(got) {
		t.Errorf("NaN became %v", got)
	}
	if got := WholeNumbers(nil); len(got) != 0 {
		t.Errorf("no metadata became %v", got)
	}
}
