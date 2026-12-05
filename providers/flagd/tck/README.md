# flagd Provider Conformance Suite

This module runs the cross-language [OpenFeature Provider TCK](../../../tools/tck/README.md) against
the flagd provider, plus flagd-testbed's flagd-specific extension scenarios. Together they replace
the e2e suites that ran the testbed's gherkin directly; only the configuration scenarios, which need
no backend, stay [next door](../e2e/README.md).

The suites themselves, their declarations and the extension steps are in
[`tests/flagd/conformance`](../../../tests/flagd/conformance), so flagd's own integration tests can
run the same suite against a testbed image built from flagd's sources (`conformance.WithImage`).
[`tck_test.go`](tck_test.go) is three calls into it. The layout and the exclusion mechanism are in the [harness
README](../../../tools/tck/README.md#running-it); the reasoning is [Appendix F's][appendix-f-ci].

```bash
make tck                                 # from the repository root
go test -tags=tck -timeout=20m ./...     # equivalently, from here
```

Docker is the only prerequisite. No checkout of the testbed is needed: the stack, the extension
scenarios and the custom certificate come from the `github.com/open-feature/flagd-testbed/v4` Go
module pinned in `go.mod`, written to a temporary directory per suite.

## What it runs

`TestFlagdRPCConformance`, `TestFlagdInProcessConformance` and `TestFlagdFileConformance`, separate
suites because the resolvers are separately conformant. All three run against the testbed's own Compose stack, flagd plus an
envoy sidecar, whose launchpad already implements the control API. Its image defaults to the release
the module was cut from, so bumping the module in `go.mod` moves the image, the scenarios and the
certificate together. The file suite points `FLAGS_DIR` at a host directory, where the launchpad
writes `allFlags.json`; the provider reads it from there, polling every 100 ms.

## What each resolver declares

Measured, with the requirement each row turns on.
[`conformance.go`](../../../tests/flagd/conformance/conformance.go) carries the short form beside
each declaration.

| Capability | RPC | in-process | file | Why |
| --- | --- | --- | --- | --- |
| `@stale` | **no** | yes | no | File: the only outage the control API can stage stops flagd's listeners, and a file already on disk survives it. RPC goes straight to `PROVIDER_ERROR` on connection loss and never emits `PROVIDER_STALE`; in-process emits it and escalates after the retry grace period. Requirement 5.1.1 permits both, so no deviation — but an application switching resolver silently stops receiving stale events. |
| `@reinitialization` | no | no | no | `Init` after `Shutdown` never completes. Requirement 2.5.2 makes reuse permitted, not required, so this skips rather than fails. |
| `@large-integers` | no | no | no | Not a provider property: `large-integer-flag` is absent from `flagd-testbed`, so nothing can be established. [flagd-testbed#392][testbed-392], named so the withholding does not outlive its reason. |
| `@numeric-coercion` | yes | yes | yes | Declared although one scenario fails — see below. |
| `@disabled-flags` | yes | yes | yes | Expected to split by architecture and does not: flagd answers reason `DISABLED` with an empty variant and a zero value, RPC recognises that pair and keeps the caller's default (`isDefaultOrDisabledFallback`), in-process reads the state out of the synced ruleset. |
| `@standard-reasons` | yes | yes | yes | flagd reports Appendix F's mapping exactly; all nine executed rows of `reason.feature` pass in both. It composes with `@targeting` and `@disabled-flags`, both declared, so none of them skip. |
| `@string-typing` | yes | yes | yes | flagd's definitions carry a type per flag, so a non-string flag asked for through the string accessor is a genuine mismatch. Gates the boolean and integer rows; both pass in both resolvers. |
| `@fully-typed-values` | yes | yes | yes | The same question for `float-flag` and `object-flag`, split out by spec `bda599f1` for backends that type booleans and integers natively and keep floats and structures as text. flagd is not one — a flag definition states its own type, floats and objects included — so both tags are declared and all four scenarios keep running. |
| everything else | yes | yes | yes | |

The two rows that turn on a backend gap rather than a provider property follow [Appendix F's first
rule for declaring][appendix-f-rules] rather than a judgement made here — the unit is the scenario,
not the tag. `@numeric-coercion` has three scenarios and this backend can answer two;
`@large-integers` has one and it cannot be asked at all.

## The one known deviation

flagd **does** coerce — `integer-flag` (10) requested as a float comes back as 10 with reason
`STATIC` and no error code, in both resolvers — and gets the other direction wrong: `float-flag`
(0.5) requested as an integer comes back as **0 with no error code at all** rather than
`TYPE_MISMATCH` with the caller's default, so the fractional part is discarded silently. So the
capability is declared, the scenario fails, and a `tck.TrackedDeviation` naming
[go-sdk-contrib#923](https://github.com/open-feature/go-sdk-contrib/issues/923) explains it. Withholding the tag
would replace that failure with three skips that cannot distinguish "does not coerce" from "coerces,
and loses information one way round". The price is a second failure that is not flagd's —
`integral-float-flag` is absent from the testbed — named in the deviation summary.

## flagd-testbed extensions

All three suites also run flagd-testbed's [`tck-extensions`][tck-extensions] scenarios, the flagd-specific
ones the canonical set does not ask. Each suite selects the scenarios tagged with its resolver and
excludes three tags: `@fractional-v2`, since both resolvers bucket with v3; `@ext-config`, which
builds options with no provider; and `@resolve`, which needs the `resolve` operator this provider's
evaluator does not implement yet. The file suite also excludes `@ext-connection`, all about a gRPC
connection it does not have, and `@metadata-provider`, whose selector flag file the launchpad leaves
out of `allFlags.json`. The flagd steps
(`an option …`, the two envoy steps) are in
[`steps.go`](../../../tests/flagd/conformance/steps.go).

## The tally

Scenario counts are in the CI log of each run. Failures on flagd-testbed v4.0.0-beta.2, none of them
wiring:

- **Canonical, in-process and file:** the lossy narrowing above.
- **Connection via TargetUri, RPC:** the RPC resolver does not dial an `envoy://` target; the e2e
  suite excludes `@targetURI` for RPC for the same reason.
- **Metadata, in-process (four scenarios) and file (one):** integer metadata comes back as
  `float64`.

[testbed-392]: https://github.com/open-feature/flagd-testbed/pull/392
[tck-extensions]: https://github.com/open-feature/flagd-testbed/tree/main/tck-extensions

[appendix-f-ci]: https://github.com/open-feature/spec/blob/main/specification/appendix-f-provider-conformance.md#running-the-suite-in-ci
[appendix-f-rules]: https://github.com/open-feature/spec/blob/main/specification/appendix-f-provider-conformance.md#rules-for-declaring
