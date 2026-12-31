# OFREP Provider Conformance Suite

Runs the cross-language [OpenFeature Provider TCK](../../../tools/tck/README.md) against the
[OFREP provider](../). It asks whether the provider implements the provider contract the same way
every other provider does, rather than whether it works — which is why it is a module of its own
(formerly `providers/ofrep/e2e`, which held nothing else) and why a red result here means something
different from a red e2e run. The layout and the exclusion mechanism are in the [harness
README](../../../tools/tck/README.md#running-it); the reasoning is [Appendix F's][appendix-f-ci].

```bash
make tck                                 # from the repository root
go test -tags=tck -timeout=20m -v ./...  # equivalently, from here; without -v a green run shows nothing
```

Docker is the only prerequisite; there is no submodule to check out and no container code in
`tck_test.go`.

## Backend

The unmodified `flagd-testbed` image, described by
[`tests/flagd-testbed/docker-compose.yaml`](../../../tests/flagd-testbed/docker-compose.yaml). flagd
serves the OFREP API on container port **8016** alongside its own protocols and the launchpad control
API on **8080**, so the provider is exercised against a real, conformant OFREP backend seeded with the
canonical flag set, with no new image. Only this suite reads that Compose file, and it asks the
harness for 8016. The flagd suites take their stack from the `flagd-testbed/v4` Go module, which pins
the same release for them.

## What it claims

The OFREP provider is stateless: `Metadata`, the five typed `*Evaluation` methods and `Hooks`, and
neither `openfeature.EventHandler` nor `openfeature.StateHandler`. Nothing is claimed by default, so
[`tck_test.go`](tck_test.go) lists every claim, with the short form of each reason.

| Capability | Claimed | Why |
| --- | --- | --- |
| `@object` | yes | `ObjectEvaluation` passes the decoded JSON object through, and every scalar request against it reports `TYPE_MISMATCH`. |
| `@numeric-coercion` | yes | `ResolveInt` round-trips the decoded `float64` through `int64` and reports `TYPE_MISMATCH` when lossy. The other direction is deliberately loose — `integer-flag` as a float returns `10.0`, JSON having one number type — and has a passing scenario of its own, widening being lossless. |
| `@variants` | yes | The response carries `variant` and the provider passes it into `ResolutionDetail`; all eight rows pass. |
| `@targeting` | yes | The evaluation context is the OFREP request body, so `targeting-key-flag` resolves `hit` for a matching key and `miss` otherwise. |
| `@standard-reasons` | yes | The provider passes the server's `reason` through and flagd's OFREP endpoint sends Appendix F's mapping. Composes with `@targeting` and `@disabled-flags`, both claimed, so none of its scenarios skips. |
| `@disabled-flags` | yes | Expected to be impossible here and is not — see below. |
| `@string-typing` | yes | The wire format is JSON, so a boolean arrives as a JSON boolean and each typed resolver in `internal/evaluate/flags.go` type-asserts before it returns; nothing formats a resolved value. Gates the boolean and integer rows, and both pass. |
| `@fully-typed-values` | yes | The same question for `float-flag` and `object-flag`, split out by spec `bda599f1`. JSON distinguishes a number and an object from a string just as it does a boolean, so these arrive typed too and the assertion holds. Both tags claimed, all four scenarios pass. |
| `@events` | no | No `EventChannel`; the provider can never publish a provider event. |
| `@configuration-change`, `@stale` | no | Follow from `@events`. Values do change on the next evaluation; nothing signals that they did. |
| `@lifecycle`, `@unavailable` | no | Nothing to initialise or shut down, so `lifecycle.feature` would assert SDK behaviour: the SDK synthesises `PROVIDER_READY` for a provider with no `StateHandler`, even against a backend that does not exist. |
| `@large-integers` | yes | The value arrives as a JSON number decoded into `float64`, which holds 2^53 - 1 exactly, so `ResolveInt` returns it unchanged. |

The capabilities it does not claim skip 8 of the 65 canonical scenarios; the remaining **57 run**, which is
the part that catches cross-language disagreements.

**`@disabled-flags` was expected to be impossible here.** The capability is gated because a disabled
flag's resolution depends on where the caller's default is substituted, and OFREP is the clearest
case of a backend that decides. All four rows pass anyway: flagd's OFREP endpoint answers `200` with
`{"key":…,"reason":"DISABLED"}` and no `value` member, and a response only has to distinguish a
disabled flag from a resolved one rather than carry the default. Each typed resolver in
`internal/evaluate/flags.go` checks the reason before it type-asserts — without that branch the
missing `value` would come back as `TYPE_MISMATCH`, so the branch earns the tag rather than JSON
decoding doing it by accident.

## The results

The suite has no extension scenarios, so its one result is conformance; own tests are reported as
none. `make tck` prints the claims and both lines last and adds them to the job summary. A scenario is
a subtest, `TestOFREPConformance/conformance/<scenario>`.

Every scenario that runs passes on `flagd-testbed:v4.0.0-beta.5`, and no known deviation is recorded.

On `flagd-testbed:v3.8.0` this suite failed between 3 and 41 scenarios. Three always failed, on flags
that image did not serve: `integral-float-flag` and `large-integer-flag`, which
[flagd-testbed#392][testbed-392] added. Up to 38 more failed at random, because flagd reported ready
before it served the flags and this provider has no initialisation to block on.
[flagd#2050][flagd-2050] makes flagd wait for its flag store, and the pinned image has it. A
`FLAG_NOT_FOUND` or a stale value on a served flag is a failure to investigate, not noise.

[testbed-392]: https://github.com/open-feature/flagd-testbed/pull/392
[flagd-2050]: https://github.com/open-feature/flagd/pull/2050

[appendix-f-ci]: https://github.com/open-feature/spec/blob/main/specification/appendix-f-provider-conformance.md#running-the-suite-in-ci
