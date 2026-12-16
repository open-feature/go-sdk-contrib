module github.com/open-feature/go-sdk-contrib/providers/go-feature-flag

go 1.26.0

require (
	github.com/bluele/gcache v0.0.2
	github.com/open-feature/go-sdk v1.20.1
	github.com/open-feature/go-sdk-contrib/providers/ofrep v0.1.7
	github.com/stretchr/testify v1.12.1
	github.com/thomaspoignant/go-feature-flag/modules/core v0.8.4
)

require (
	github.com/antlr4-go/antlr/v4 v4.13.1 // indirect
	github.com/blang/semver/v4 v4.0.0 // indirect
	github.com/diegoholiveira/jsonlogic/v3 v3.11.3 // indirect
	github.com/nikunjy/rules v1.5.0 // indirect
	go.uber.org/mock v0.6.0 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/exp v0.0.0-20260813180055-c1d0aacb2297 // indirect
)

// github.com/go-feature-flag/rules is our maintained fork of github.com/nikunjy/rules (slow to merge changes).
// Mirrors the replace in modules/core: replace directives are not inherited from dependencies.
replace github.com/nikunjy/rules => github.com/go-feature-flag/rules v0.0.0-20261213172105-a3e13064ce93
