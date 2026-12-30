package tck

import "testing"

// The version of the module an adopter requires, or the constant where the go
// command names none: the TCK's own tests, a workspace or a replace directive.
func TestTheTCKVersionPrefersTheModules(t *testing.T) {
	for asked, want := range map[string]string{
		"":                                   Version,
		"(devel)":                            Version,
		"v0.2.0":                             "0.2.0",
		"v0.0.0-20261231000000-0123456789ab": "0.0.0-20261231000000-0123456789ab",
	} {
		if got := tckVersionFrom(asked); got != want {
			t.Errorf("tckVersionFrom(%q) = %q, want %q", asked, got, want)
		}
	}
}
