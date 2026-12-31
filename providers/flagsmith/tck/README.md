# Flagsmith Provider Conformance Suite

This module runs the [OpenFeature provider conformance suite](../../../tools/tck/README.md)
([open-feature/spec#417](https://github.com/open-feature/spec/issues/417)) against the
[Flagsmith provider](../), once with remote and once with local evaluation.

```bash
make tck                                  # from the repository root
go test -tags=tck -timeout=15m -v ./...   # equivalently, from here; without -v a green run shows nothing
```

It needs Docker. The backend is
[flagsmith-tck-testbed](https://github.com/Flagsmith/flagsmith-tck-testbed) `0.6.0`: Flagsmith's Edge
Proxy with the canonical flags and the control API. Nothing talks to Flagsmith's hosted API.

## What is tested

The provider as `flagsmith.NewProvider(client)` creates it, with a server-side key. A boolean is then
the flag's value. The option `WithUsingBooleanConfigValue`, which returns the enabled state instead,
is not covered.

| Suite | Claimed |
| --- | --- |
| `flagsmith-remote` | `@object`, `@disabled-flags`, `@large-integers`, `@string-typing`, `@targeting` |
| `flagsmith-local` | none, see [Local evaluation](#local-evaluation) |

## Not claimed

What passed in an extra run with everything claimed, in which the local suite also waited for the
first flags. Both suites gave the same numbers.

| Capability | Passed when claimed | Why it is not claimed |
| --- | --- | --- |
| `@standard-reasons` | 8 of 9 | A targeting key alone gives `TARGETING_MATCH`, even when no rule matches. |
| `@numeric-coercion` | 2 of 3 | An integral float stored as `"10.0"` is not read as an integer. |
| `@fully-typed-values` | 0 of 2 | Flagsmith stores floats and objects as strings. |
| `@variants` | 0 of 8 | The provider returns no variant; the testbed's flags are not multivariate. |
| `@events`, `@configuration-change`, `@stale` | 0 of 2 | The provider emits no events. |
| `@lifecycle`, `@reinitialization` | 3 of 3 | The provider has no `initialize` or `shutdown`, so the scenarios only exercise the SDK. |
| `@unavailable` | 0 of 3 | The provider is ready even when it cannot reach Flagsmith. |

## Local evaluation

The provider has no `initialize`, so the SDK reports it `READY` as soon as it is registered, while the
client is still fetching the environment. Until the flags arrive (a few milliseconds in the extra run above), every
evaluation returns the code default with `GENERAL`. The suite does not wait for them, so it fails
every basic scenario that evaluates a flag. Each is listed as a known deviation
([flagsmith-tck-testbed#19](https://github.com/Flagsmith/flagsmith-tck-testbed/issues/19)). With
nothing to evaluate against at that point, the local suite claims no capability.
