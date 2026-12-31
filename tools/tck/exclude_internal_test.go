package tck

import "testing"

func TestExcludeExpression(t *testing.T) {
	for _, tc := range []struct {
		tags []string
		want string
	}{
		{nil, ""},
		{[]string{"@ext-config"}, "~@ext-config"},
		{[]string{"@fractional-v2", "@resolve"}, "~@fractional-v2 && ~@resolve"},
	} {
		if got := excludeExpression(tc.tags); got != tc.want {
			t.Errorf("excludeExpression(%v) = %q, want %q", tc.tags, got, tc.want)
		}
	}
}
