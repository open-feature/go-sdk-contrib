# flagd Provider Conformance Suite

This module runs the cross-language [OpenFeature Provider TCK](../../../tools/tck/README.md) against
the flagd provider. It answers a different question from the [e2e suites next door](../e2e/README.md)
— not "does flagd work?" but "does the flagd provider implement the provider contract the same way
every other provider does?" — which is why it is a module of its own and why a red result here means
something different. The layout and the exclusion mechanism are in the [harness
README](../../../tools/tck/README.md#running-it); the reasoning is [Appendix F's][appendix-f-ci].

```bash
make tck                                 # from the repository root
go test -tags=tck -timeout=20m -v ./...  # equivalently, from here; without -v a green run shows nothing
```

Docker is the only prerequisite. No checkout of the testbed is needed: the stack, the extension
scenarios and the custom certificate come from the `github.com/open-feature/flagd-testbed/v4` Go
module pinned in `go.mod`, written to a temporary directory per suite.

## What it runs

`TestFlagdRPCConformance` and `TestFlagdInProcessConformance`, separate suites because the two
resolvers are separately conformant. Each gives two results, as the subtests `conformance`, the
canonical scenarios, and `own_tests`, flagd-testbed's extension scenarios. Both run against the testbed's own Compose stack, flagd plus an
envoy sidecar, whose launchpad already implements the control API. Its image defaults to the release
the module was cut from, so bumping the module in `go.mod` moves the image, the scenarios and the
certificate together.

## What each resolver claims

Nothing is claimed by default, so [`tck_test.go`](tck_test.go) lists every claim. Measured, with the
requirement each row turns on.

| Capability | RPC | in-process | Why |
| --- | --- | --- | --- |
| `@reinitialization` | yes | **no** | In-process, `Init` after `Shutdown` never completes: `Shutdown` leaves the service's ready flag set and its `sync.Once` guards used, so a second `Init` gets neither a ready event nor a ready signal. Requirement 2.5.2 makes reuse permitted, not required, so this skips rather than fails. |
| `@numeric-coercion` | yes | yes | Both widen an integer asked for as a float, and answer `TYPE_MISMATCH` to `float-flag` (0.5) asked for as an integer. |
| `@disabled-flags` | yes | yes | Expected to split by architecture and does not: RPC gets reason `DISABLED` from flagd with no value, so the caller's default stays; in-process reads the state out of the synced ruleset and does the same. |
| `@standard-reasons` | yes | yes | flagd reports Appendix F's mapping exactly; all nine executed rows of `reason.feature` pass in both. It composes with `@targeting` and `@disabled-flags`, both claimed, so none of them skip. |
| `@string-typing` | yes | yes | flagd's definitions carry a type per flag, so a non-string flag asked for through the string accessor is a genuine mismatch. Gates the boolean and integer rows; both pass in both resolvers. |
| `@fully-typed-values` | yes | yes | The same question for `float-flag` and `object-flag`, split out by spec `bda599f1` for backends that type booleans and integers natively and keep floats and structures as text. flagd is not one — a flag definition states its own type, floats and objects included — so both tags are claimed and all four scenarios keep running. |
| every other capability | yes | yes | `@caching` is reserved and cannot be claimed. |

## flagd-testbed extensions

Both suites also run flagd-testbed's [`tck-extensions`][tck-extensions] scenarios, the flagd-specific
ones the canonical set does not ask, as their own tests. Each suite selects the scenarios tagged with
its resolver; the others, and the excluded ones, are listed as skipped with the tag. Both
exclude `@fractional-v2`, since both resolvers bucket with v3, and `@ext-config`, which builds options
with no provider. RPC also excludes `@resolve`: the flagd in the testbed image, v0.19.0, has no
`resolve` operator. In-process evaluates in the provider, which has it. The flagd steps
(`an option …`, the two envoy steps) are in [`extensions_test.go`](extensions_test.go).

## The results

`make tck` prints each suite's claims and both results last, and adds them to the job summary. A
scenario is a subtest, `TestFlagdRPCConformance/conformance/<scenario>` or `.../own_tests/<scenario>`.

On flagd-testbed v4.0.0-beta.2 conformance passes for both resolvers and the own tests fail, so the
job is red. None of the failures is wiring, and none is excluded:

- **Connection via TargetUri, RPC:** the RPC resolver does not dial an `envoy://` target
  ([go-sdk-contrib#1134][issue-1134]).
- **Three metadata scenarios, in-process:** integer metadata comes back as `float64`
  ([go-sdk-contrib#1135][issue-1135]).
- **Intermittent, either resolver:** a scenario that modifies a flag can fail with `POST /change … returned 500` after 5 s. This is a race in the testbed's launchpad, not the provider.

[issue-1134]: https://github.com/open-feature/go-sdk-contrib/issues/1134
[issue-1135]: https://github.com/open-feature/go-sdk-contrib/issues/1135
[tck-extensions]: https://github.com/open-feature/flagd-testbed/tree/main/tck-extensions

[appendix-f-ci]: https://github.com/open-feature/spec/blob/main/specification/appendix-f-provider-conformance.md#running-the-suite-in-ci
