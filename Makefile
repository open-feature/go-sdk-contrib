ALL_GO_MOD_DIRS := $(shell find . -type f -name 'go.mod' -exec dirname {} \; | sort)
MODULE_TYPE ?= providers
FLAGD_TESTBED = flagd-testbed
FLAGD_SYNC = sync-testbed
GOLANGCI_LINT_VERSION := v2.13.2
GOBIN := $(or $(shell go env GOBIN),$(shell go env GOPATH | cut -d: -f1)/bin)

# Conformance suites live in providers/<name>/tck modules: `make tck` runs them,
# everything else is `make e2e`. Their `//go:build tck` tag keeps them out of untagged runs.
TCK_GO_MOD_DIRS := $(filter-out ./tools/%,$(filter %/tck,$(ALL_GO_MOD_DIRS)))
E2E_GO_MOD_DIRS := $(filter-out $(TCK_GO_MOD_DIRS),$(ALL_GO_MOD_DIRS))
TCK_TIMEOUT ?= 20m

workspace-init:
	go work init
	$(foreach module, $(ALL_GO_MOD_DIRS), go work use $(module) &&) true

workspace-update:
	$(foreach module, $(ALL_GO_MOD_DIRS), go work use $(module) &&) true

test:
	go list -f '{{.Dir}}/...' -m | xargs -I{} go test -v {}

# call with TESTCONTAINERS_RYUK_DISABLED="true" to avoid problems with podman on Macs
#
# The second command compiles the conformance suites without running them.
e2e:
	go clean -testcache && go list -f '{{.Dir}}/...' -m | xargs -I{} go test -timeout=15m -tags=e2e {}
	status=0; for dir in $(TCK_GO_MOD_DIRS); do go test -timeout=3m -tags=tck -run '^$$' $$dir/... || status=1; done; exit $$status
# A module with a .tck-advisory file only warns on failure.
tck:
	status=0; for dir in $(TCK_GO_MOD_DIRS); do go test -count=1 -timeout=$(TCK_TIMEOUT) -tags=tck $$dir/... || if [ -f $$dir/.tck-advisory ]; then echo "::warning::$$dir failed (advisory, see $$dir/.tck-advisory)"; else status=1; fi; done; exit $$status

lint:
	go install -v github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	$(foreach module, $(ALL_GO_MOD_DIRS), ${GOBIN}/golangci-lint run $(module)/...;)

vulncheck:
	go install golang.org/x/vuln/cmd/govulncheck@latest
	$(foreach module, $(ALL_GO_MOD_DIRS), cd $(module) && ${GOBIN}/govulncheck ./... && cd - > /dev/null;)

new-provider:
	mkdir ./providers/$(MODULE_NAME)
	cd ./providers/$(MODULE_NAME) && go mod init github.com/open-feature/go-sdk-contrib/providers/$(MODULE_NAME) && touch README.md
	$(MAKE) append-to-release-please MODULE_TYPE=providers MODULE_NAME=$(MODULE_NAME)

new-hook:
	mkdir ./hooks/$(MODULE_NAME)
	cd ./hooks/$(MODULE_NAME) && go mod init github.com/open-feature/go-sdk-contrib/hooks/$(MODULE_NAME) && touch README.md
	$(MAKE) append-to-release-please MODULE_TYPE=hooks MODULE_NAME=$(MODULE_NAME)

append-to-release-please:
	jq '.packages += {"${MODULE_TYPE}/${MODULE_NAME}": {"release-type":"go","package-name":"${MODULE_TYPE}/${MODULE_NAME}","bump-minor-pre-major":true,"bump-patch-for-minor-pre-major":true,"versioning":"default","extra-files": []}}' release-please-config.json > tmp.json
	mv tmp.json release-please-config.json
