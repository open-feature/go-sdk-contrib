# flagd provider configuration tests

`config_test.go` runs `gherkin/config.feature` from the `flagd-testbed` submodule: option defaults,
explicit options and environment variables. It needs no backend and runs with the unit tests.

The scenarios that need flagd run in the [Provider Conformance Suite](../tck/README.md), for every
resolver: the canonical TCK scenarios plus the testbed's flagd-specific `tck-extensions`.
