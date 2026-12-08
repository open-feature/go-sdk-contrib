# flagd API testkit

> [!WARNING]
> This module is experimental and may change in future versions.

A conformance suite for implementations of the [flagd-api](../flagd-api/README.md) `Evaluator` interface, the Go counterpart of the Java [`flagd-api-testkit`](https://github.com/open-feature/java-sdk-contrib/tree/main/tools/flagd-api-testkit).

It runs the evaluator Gherkin features of the [flagd testbed](https://github.com/open-feature/flagd-testbed) (`evaluator/` directory) with [godog](https://github.com/cucumber/godog) against your evaluator.
The features and their flag configuration are **bundled in this module** (`features/`, `flags/`), pinned to testbed `v3.11.0` (`testkit.TestbedVersion`); you need no submodule of your own.

The module depends only on `flagd-api` and godog, not on the flagd provider or flagd/core.

## Usage

Add the module as a test dependency and write one test:

```go
import testkit "github.com/open-feature/go-sdk-contrib/tools/flagd-api-testkit"

func TestEvaluatorConformance(t *testing.T) {
	testkit.Run(t, func(flagsJSON string) (testkit.Evaluator, error) {
		evaluator := myevaluator.New()
		return evaluator, evaluator.SetFlags(flagsJSON)
	})
}
```

The factory is called once per scenario with the bundled flag configuration (`testkit.Flags()`).
Every scenario runs as a subtest of `t`.

To skip scenarios your evaluator does not support yet, exclude their tags, like `@ExcludeTags` on a Java testkit subclass:

```go
testkit.Run(t, factory, testkit.WithExcludedTags("fractional-v1", "fractional-v2"))
```

## What it checks

The steps resolve flags through the `Evaluator` and apply the flagd provider's conventions (see the [flagd-api README](../flagd-api/README.md#conventions)):

- on an error, the default value, reason `ERROR` and the error code, normalized to `FLAG_NOT_FOUND`, `TYPE_MISMATCH`, `PARSE_ERROR` or `GENERAL`;
- for reason `DISABLED`, the default value;
- for reason `FALLBACK`, the default value with reason `DEFAULT`.

Context values use `bool`, `string`, `int64`, `float64` and `map[string]any`; the targeting key is passed as `targetingKey`.

## Updating the bundled features

The features are copied from the flagd provider's `flagd-testbed` submodule:

```sh
# from tools/flagd-api-testkit/, after updating providers/flagd/flagd-testbed
make update-features
```

Then update `TestbedVersion` in `testkit.go`.
