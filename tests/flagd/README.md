# flagd test support

## `conformance`

The flagd provider's run of the [OpenFeature Provider TCK](../../tools/tck/README.md), with
flagd-testbed's `tck-extensions`, for each resolver. The stack, scenarios and certificate come from
the `github.com/open-feature/flagd-testbed/v4` Go module; no checkout is needed.

```go
func TestRPC(t *testing.T) {
	conformance.Run(t, conformance.RPC)
}
```

`conformance.WithImage(repo, tag)` runs a testbed image built from local flagd sources, which is how
flagd's own integration tests can share the suite. What each resolver declares is in
[`providers/flagd/tck/README.md`](../../providers/flagd/tck/README.md).

## `testframework`

Step definitions for the testbed's configuration scenarios, which need no backend.

v3 removed the earlier testcontainers runner (`NewTestbedRunner`) and its provider, flag, event and
context steps: run `conformance` instead.
