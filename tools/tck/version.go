package tck

import (
	"os/exec"
	"runtime/debug"
	"strings"
)

// Version is this module's version, which a conformance report names.
const Version = "0.1.0" // x-release-please-version

// moduleVersion is the version of a module the running test was built with, or
// "" when it cannot be established.
//
// A library package's test binary carries no dependency list, so the go command
// is asked as well. go test runs in the package's directory, which makes that
// the adopter's own module graph, and puts its go command on PATH.
func moduleVersion(path string) string {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range info.Deps {
			if dep == nil || dep.Path != path {
				continue
			}
			// A replace directive means the code being run is not the version
			// the requirement names.
			if dep.Replace != nil {
				if dep.Replace.Version == "" {
					return "(devel)"
				}
				return dep.Replace.Version
			}
			return dep.Version
		}
	}

	out, err := exec.Command("go", "list", "-m", "-f",
		`{{if .Replace}}{{or .Replace.Version "(devel)"}}{{else}}{{.Version}}{{end}}`, path).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
