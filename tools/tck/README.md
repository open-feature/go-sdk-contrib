# OpenFeature Provider TCK (Go)

A conformance suite any OpenFeature Go provider can adopt to verify that it implements the provider
contract of the specification.

This module is the Go implementation of [Appendix F][appendix-f]. It runs the same Gherkin
scenarios, against the same canonical flag set, driven through the same backend control API, as
every other language's TCK — that shared basis is the point, because "conformant" only means
something if the question is identical everywhere. **What the suite asks, why each capability is
gated, and what a conformance claim is worth are settled in Appendix F**; this file documents the Go
binding of it.

**Status: proof of concept.** The scenario set is a representative subset covering each
architectural mechanism once, not exhaustive coverage. Breaking changes should be expected.
Tracking issue: [open-feature/spec#417][tracking].

## Quick start

One test function and one Docker Compose file, in a module of their own. The suite owns the whole
lifecycle — the stack, the discovered host ports, the control API, provider registration, the
readiness wait, the per-scenario reset and the teardown. **If you find yourself writing test
infrastructure, that is a defect here rather than something for you to work around.**

```go
//go:build tck

func TestMyProviderConformance(t *testing.T) {
	tck.Run(t,
		tck.WithName("my-provider"),
		tck.WithComposeFile("testdata/docker-compose.yaml"),
		tck.WithBackendPorts(8013),
		tck.WithProviderFromEndpoint(func(_ context.Context, e tck.BackendEndpoint) (openfeature.FeatureProvider, error) {
			port, err := e.Port(8013)
			if err != nil {
				return nil, err
			}
			return myprovider.New(e.Host(), port), nil
		}),
		tck.WithUnavailableProvider(func(context.Context) (openfeature.FeatureProvider, error) {
			return myprovider.New("localhost", 9999), nil
		}),
		tck.WithCapabilities(tck.Events, tck.ConfigurationChange, tck.Lifecycle, tck.UnavailableInit, tck.Object,
			tck.NumericCoercion, tck.LargeIntegers),
	)
}
```

Each scenario becomes a Go subtest, so `-run` selects one the usual way and a failure names a
scenario. A run that leaves canonical scenarios out fails as incomplete, because it is not a
conformance result. The canonical feature files and flag set arrive as an ordinary Go dependency, so
**adopting this module needs no git submodule** — see [The spec module](#the-spec-module).
Configuration is functional options rather than a struct, and a missing or contradictory one is
reported by name before anything starts.

### Where it goes

**`providers/<name>/tck`, a module of its own, beside the provider's e2e suite rather than inside
it.** *Beside* is [Appendix F's reasoning][appendix-f-ci], and in Go the directory is additionally
what selects the suite, so nothing depends on what the tests are called. A *module* rather than a
plain directory, because a directory would fall under the provider's own module and drag
testcontainers, a Compose client and this package into the dependency graph of every application
that imports the provider. `go mod init github.com/you/.../providers/<name>/tck` and a `replace`
back to the provider is the whole of the setup; `make workspace-update` adds it to the workspace.

Give the suite file a **`//go:build tck`** constraint. That is not what selects it and not what
excludes it from `make e2e` — see [Running it](#running-it). Its one job is the untagged build:
without it, `make test` and a bare `go test ./...` in your module would start a Docker stack. Keep
the guard test and any package doc file untagged, so they still compile when the suite does not.

## Options

`tck.WithName` and a provider factory are always required; which factory, and whether a Compose file
is needed, depends on whether the provider has a backend.

| Option | Required | Default | Meaning |
| --- | --- | --- | --- |
| `tck.WithName(name)` | yes | — | the provider's **mode** — `flagd-rpc`, `flagd-in-process` — used in failure messages and reported as the configuration under test |
| `tck.WithProviderFromEndpoint(f)` | one of the two | — | provider factory for the Compose path; receives the discovered `tck.BackendEndpoint` |
| `tck.WithProvider(f)` | one of the two | — | provider factory for the manual path, used with `tck.WithControl` |
| `tck.WithComposeFile(path)` | with `…FromEndpoint` | — | the Compose file, resolved relative to the package directory |
| `tck.WithBackendPorts(ports...)` | with `…FromEndpoint` | — | container-internal ports the *provider* connects to; the control port is exposed automatically and must not be listed |
| `tck.WithBackendService(name)` | no | `backend` | the Compose service hosting both the control API and the backend |
| `tck.WithControlPort(port)` | no | `8080` | container-internal port of the control API |
| `tck.WithAdditionalPorts(service, ports...)` | no | none | extra service → ports, for stacks with more than one service |
| `tck.WithBackendConfiguration(name)` | no | `default` | the *backend's* named flag configuration, passed to `POST /start`; not the provider's mode |
| `tck.WithStartupTimeout(d)` | no | 60s | how long to wait for the stack and its control API |
| `tck.WithControl(c)` | manual path | — | a `tck.BackendControl` of your own — see [Controlling the backend](#controlling-the-backend) |
| `tck.WithUnavailableProvider(f)` | for `@unavailable` | — | a provider pointed at nothing, for the dead-backend scenarios |
| `tck.WithCapabilities(caps...)` | no | none | what this provider claims to support — see [Declaring capabilities](#declaring-capabilities) |
| `tck.WithKnownDeviations(devs...)` | no | none | required behaviour this provider does not have — see [Known deviations](#known-deviations) |
| `tck.WithEventTimeout(d)` | no | 12s | how long to wait for an expected provider event |
| `tck.WithReadyTimeout(d)` | no | 30s | how long to wait for `READY`; also bounds the client-state step and each direct `Init` and `Shutdown` |
| `tck.WithFeatures(fsys)` | no | none | extension feature files — see [Extending it](#extending-it) |
| `tck.WithSteps(register)` | no | none | extension step definitions |
| `tck.WithIncludeTags(tags...)` | no | none | run only the extension scenarios carrying one of these tags — see [Selecting extension scenarios](#selecting-extension-scenarios) |
| `tck.WithExcludeTags(tags...)` | no | none | skip the extension scenarios carrying any of these tags |

`tck.BackendEndpoint` is what the factory receives: `Host()` and `Port(internal)`, plus
`ServiceHost`/`ServicePort` for a named service. `Port` returns an error for a container port that
was never declared, naming the missing option, rather than handing the provider a `0` that surfaces
later as what looks like a provider defect.

`tck.WithEventTimeout` is the knob that most often needs changing: a streaming provider sees a
configuration change in milliseconds, one polling every 30 seconds may need most of a poll interval,
and too low a value reports impatience as a timeout.

**The Compose file must not pin host ports** — Docker assigns them dynamically and the suite
discovers them after startup. The stack starts once per suite and is never restarted, and the suite
never sleeps after a control call; both are [Appendix F's control-API invariants][appendix-f-control]
rather than local policy, so a scenario that is flaky immediately after a control call is a defect in
the backend's control API. Mixing the Compose and manual paths is refused rather than silently
resolved.

## When a run passes

A run gives two results, and `tck.Run` fails the test when either one fails:

| Result | Subtest | Fails when |
| --- | --- | --- |
| conformance | `TestX/conformance` | a basic scenario, or one whose capabilities are all claimed, failed or did not run |
| own tests | `TestX/own_tests` | an extension scenario failed or did not run, an extension step is undefined, or an extension file does not load |

Both are printed with their tally, passed or not, after the claims: the capabilities claimed, not
claimed and not expressible in Go, the type of backend control and any known deviations. A capability
left unclaimed whose scenarios alone test a `MUST` is marked: `@lifecycle` (requirements 2.8.2 and
2.8.3), `@unavailable` (2.8.3) and `@object` (2.2.2.1). The run does not fail for it. Only the capability gate may skip a canonical
scenario, so a `-run` selection that leaves some out fails. A run-integrity check that fails, such as
a changed asset set or a reserved or unknown tag on a collected scenario, means there is **no result**:
the test fails before any scenario runs. A result is also **no result** when a step, factory or
control of your own fails the test that called `tck.Run` while its scenarios run. A step definition of
yours that cannot be registered, with no feature file for it to serve, is a configuration error and
so gives no result either. A failure stays a failure: a hook that
turns one into `godog.ErrSkip` still fails the run. Leaving a capability unclaimed is the only
way to skip its scenarios, and there is no switch that lets a partial or failing run pass. [Appendix F's "When a run
passes"][appendix-f-passes] is the rule.

**Go cannot detect three ways of running nothing**, so whatever runs the suite has to: a `-run` or
`-skip` that leaves out the whole test (`go test` then succeeds with "no tests to run"), a missing
`-tags=tck` (the suite is not built, and only the guard test runs), and a `t.Skip` before `tck.Run`,
`testing.Short()` included.

### Coming from an earlier revision

- Nothing is claimed by default and `AllCapabilities` is gone: list your claims. A claim no scenario
  can test, such as `@events` alone, is refused.
- A known deviation cannot name a claimed capability, and one for a basic scenario sets `Scenario`.
- `WithSteps` steps and hooks apply to your extension scenarios only.
- Subtests are `TestX/conformance/<scenario>` and `TestX/own_tests/<scenario>`.
- The provider factory must return a new instance each time, and only HTTP 200 from the control API is
  success.

## Declaring capabilities

Each scenario exercising an optional part of the contract carries a Gherkin tag, and a provider
claims what it supports. **A scenario runs only if every capability it is tagged with is claimed;
otherwise it is skipped and reported as not claimed, never as passed.** The scenarios without a tag
are the basics and always run. The vocabulary, what each tag means, and the rules for deciding
whether to claim one are [Appendix F's][appendix-f-caps]. This is the Go spelling:

| Capability | Tag | Capability | Tag |
| --- | --- | --- | --- |
| `tck.Events` | `@events` | `tck.NumericCoercion` | `@numeric-coercion` |
| `tck.Lifecycle` | `@lifecycle` | `tck.LargeIntegers` | `@large-integers` |
| `tck.Stale` | `@stale` | `tck.Reinitialization` | `@reinitialization` |
| `tck.ConfigurationChange` | `@configuration-change` | `tck.Targeting` | `@targeting` |
| `tck.Object` | `@object` | `tck.StandardReasons` | `@standard-reasons` |
| `tck.Variants` | `@variants` | `tck.DisabledFlags` | `@disabled-flags` |
| `tck.UnavailableInit` | `@unavailable` | `tck.StringTyping` | `@string-typing` |
| `tck.FullyTypedValues` | `@fully-typed-values` | `tck.Caching` | `@caching` — reserved, **not declarable** |

**Nothing is claimed by default**, so an adoption without `tck.WithCapabilities` runs the basics
only. Claim a capability when your provider supports all of it: one failing scenario of a claimed
capability fails the run. List each claim out. There is no helper that claims all of them or all but
some, so a capability added later is not claimed by accident.

A claim that no canonical scenario can test is refused before the run, naming what to add.
`@events` alone is one: both of its scenarios also need `@configuration-change` or `@stale`.

Three of these are gated by an argument rather than by a gap in the specification, and are the ones
most likely to be withheld by a provider that is doing nothing wrong. `@numeric-coercion` borrows
flagd's coercion ADR, which the specification does not define. `@string-typing` asks for
`TYPE_MISMATCH` when a boolean or integer flag is requested as a string, and the only normative
statement nearby is Requirement 1.3.4 — a `SHOULD` on the *client*. A backend that stores flag
values as text satisfies the string accessor for every flag and has no mismatch to report, so it
withholds the tag and stays conformant.

`@fully-typed-values` is the third, and it exists because the second used to cover four scenarios
instead of two. It asks the string-typing question of a float and a structure, which a store can
lack a type for while typing booleans and integers natively — so the two tags split along the line
providers actually vary on. `providers/flagd` and `providers/ofrep` declare both. `providers/flagsmith`
declares `@string-typing` and withholds `@fully-typed-values`: `feature_state_value` is natively
boolean, integer or string, so the provider answers the first two questions and cannot be asked the
other two. Under one tag it would have withheld everything and a real defect would have been
reported as a permitted absence — which is [Appendix F's][appendix-f-caps] general rule, worth
reading before adding a capability: **a capability coarser than the variation providers actually
show will hide defects inside permitted absences.**

Appendix F has the implementation, rather than each adopter, refuse two kinds of capability, with
distinct skip reasons: a **reserved** one (`@caching` today, which no scenario carries anywhere) and
an **inexpressible** one, which the language's SDK cannot ask about at all.

**Go has no inexpressible capability, and that is measured rather than assumed.**
`Client.IntValueDetails` takes and returns an `int64` and `Client.FloatValueDetails` a `float64` —
two accessors over two types, which is why the coercion scenarios mean anything here and where
`@large-integers` gets its width. `TestTheIntegerAccessorIsWideEnoughToAskForALargeInteger` and
`TestTheIntegerAndFloatAccessorsAreDistinctTypes` pin both against the SDK's own method signatures,
so a narrowing in a future SDK fails there rather than as an apparent provider defect.
`inexpressibleCapabilities` in `capability.go` is therefore empty, and the refusal it drives is kept
exercised by tests that install an entry and drive every path it feeds.

Five checks guard the pinned assets, because every one of these failure modes is silent.

**A reserved tag on a real scenario fails the run**, naming the one line to delete
(`reservedCapabilities` in `capability.go`), so a newly added `@caching` scenario cannot be skipped
for a capability nobody may declare.

**A canonical scenario carrying a tag the vocabulary cannot resolve fails the run too**, which is
that check's own direction reversed and the one it is easy to leave out. An unknown tag gates
nothing, so its scenarios stay *mandatory for every adopter*: a suite that has not learned a new
capability does not report a new capability, it silently keeps demanding the old behaviour, and the
symptom is one provider showing unexplained failures while the rest stay green. Tags on an
adopter's own features under `extensions/` are exempt — a vendor's tags are not this suite's
vocabulary.

**The assets are fingerprinted, and `tck.Run` refuses to run against a set that is not the one this
package was written against.** This is the revision check, and it is in `Run` rather than in a test
here on purpose: an adoption is its own module, resolves the assets across its own dependency graph,
and a guarantee that held only in this module's tests would not cover the run whose numbers get
published. It is a digest over the embedded bytes rather than a comparison against `go.mod` for the
same reason — there is no condition under which it cannot answer, so it never has cause to skip. A
pin move trips `TestTheCanonicalAssetsMatchTheirDigest`, which prints the value to paste into
`canonicalAssetsDigest`.

And `TestEveryCanonicalFeatureFileIsCollected` spells the collected set out rather than deriving it
from the `//go:embed` pattern, so a feature file renamed or moved fails here instead of shrinking
the suite quietly — that is how `reason.feature` arrived, taking the count from 56 scenarios to 65.

**A declarable capability that gates no canonical scenario fails the run.** Either the assets are not
the ones this package thinks it ships, or a capability has outlived its scenarios, and in both cases
a provider could declare it and be told nothing.

### Known deviations

Not claiming a capability says its scenarios were not run. It cannot say **why**, and from the
outside a capability left unclaimed by choice and one left unclaimed because it is broken are the
same absence. `tck.WithKnownDeviations` is where that gets said:

```go
tck.WithKnownDeviations(
	tck.TrackedDeviation(
		tck.NumericCoercion,
		"https://github.com/open-feature/flagd/issues/1996",
		"The lossy half of the coercion rule is not enforced: float-flag (0.5) through the "+
			"integer API returns 0 with no error code, rather than TYPE_MISMATCH with the "+
			"code default.",
	),
	tck.KnownDeviation{
		Scenario: "An integer flag resolves as an integer",
		Summary:  "…",
	},
)
```

A deviation explains a capability you do not claim, or a basic scenario that fails, which it names in
`Scenario`. It is shown in the output and **never changes a result**: a run with a failing basic
scenario still fails, and naming a claimed capability is a configuration error, as is an issue that
is not an absolute URI. **What a deviation is
for, and why a failed scenario is not yet one, are [Appendix F's "Known deviations"][appendix-f-deviations]**
— read it before writing one. The short version, because it is where adopters go wrong: an entry
asserts the provider fails to do something it is *required* to do, so find the requirement first.

A deviation whose basic scenario passes, every row of it, is out of date: the output warns and names
the entry to remove, leaves it out, and the run's result stays what it was.

A deviation with no summary is rejected, so is one naming a reserved capability, one the SDK cannot
express, or a scenario that is not a basic one. The list is empty by default, which is silence rather
than a claim.

## Controlling the backend

`tck.BackendControl` is the single seam between the scenarios and whatever manipulates the backend,
which is why the same Gherkin runs unchanged against a containerised backend and against a provider
manipulated in-process.

**If your provider talks to a backend, drive it over the HTTP control API** in
[`control-api.yaml`][control-api], which this module exposes as bytes through `tck.ControlAPISpec()`.
You do not have to write the client: `tck.WithComposeFile` builds a `tck.HTTPControl` for you, and it
is also constructible directly with `tck.NewHTTPControl(baseURL)`.
The base URL must be built from the **dynamically mapped** host port
discovered after the stack is up. `tck.WithControlBackendConfiguration` overrides the backend
configuration, which defaults to
`tck.DefaultBackendConfiguration`, the one name Appendix F requires every backend under test to
serve.

A control also states how it drives the backend, by implementing `tck.BackendTyper`:
`tck.BackendTypeHTTP` for the normative HTTP control API, `tck.BackendTypeInProcess` for the narrow
allowance below. Both controls shipped here answer already. A control of your own that says nothing,
or anything else, is taken to be `tck.BackendTypeCustom`, so only an author who drives the backend one of those two
ways writes anything:

```go
func (c *myControl) BackendType() tck.BackendType { return tck.BackendTypeHTTP }
```

### Providers with no backend

An in-memory, environment-variable or file-based provider has nothing to connect to.
`tck.InProcessControl` is the reference for [Appendix F's in-process allowance][appendix-f-nobackend]:
no Compose file, the control supplied directly, and the provider built without an endpoint.

```go
control := tck.NewInProcessControl()

tck.Run(t,
	tck.WithName("in-memory"),
	tck.WithControl(control),
	tck.WithProvider(func(context.Context) (openfeature.FeatureProvider, error) {
		return control.NewProvider()
	}),
	tck.WithCapabilities(tck.Events, tck.ConfigurationChange, tck.Object, tck.LargeIntegers),
)
```

**A provider with an external backend must use the control API.** A backend-less control simply does
not implement `tck.ConnectionControl`, so `Stale` and `UnavailableInit` are left undeclared and their
scenarios skip; declaring them anyway fails loudly rather than passing silently.

### Serving another flag configuration

An extension scenario sometimes needs the backend on a flag set other than the baseline. A control
with another one to offer implements `tck.ConfigurationControl`, which `tck.HTTPControl` already
does, and the scenario asks for it in the step that registers the provider:

```gherkin
Given a stable provider with "metadata" configuration
```

One step rather than two, because the backend has to be serving that configuration *before* the
provider connects. The name is the backend's own, so only extension scenarios use one: the canonical
scenarios are written against the baseline every control serves. Within the scenario a reconnect
restores the configuration it asked for, and the scenario after it is taken back to the suite's own —
`POST /reset` restores flag state, not which configuration is served. A control over a single
in-process flag set does not implement the interface, and a scenario naming a configuration then
fails with the fix rather than running against the wrong flags.

## Running it

```console
make tck                                 # from the repository root
go test -tags=tck -timeout=20m -v ./...  # equivalently, from inside a conformance module
```

**Keep the `-v`.** Over a package list such as `./...`, `go test` discards all output of a package that
passes, so without it a green run shows nothing: no result, no claims, no skips.

`make tck` is `go test -v -count=1 -timeout=20m -tags=tck ./...` over the conformance modules — the
modules named `tck` under a component directory. It cuts log lines at 2000 bytes, repeats every suite's
result lines at the end, and adds them to the job summary in GitHub Actions; it fails unless every
suite is known to have succeeded. `make e2e` is the same sweep over the other modules
under `-tags=e2e`, and then those same conformance modules again under `-tags=tck` with an empty
`-run` pattern, which builds them and runs nothing. The two targets are the two halves of one
partition of the module list, and **the directory is the whole of the selector**.

**A red conformance run is not a broken build**, and why an adoption gets a step of its own rather
than a slice of an existing e2e suite is [Appendix F's "Running the suite in CI"][appendix-f-ci].
What is Go's is that two mechanisms do two jobs, and neither substitutes for the other:

| mechanism | job | what breaks without it |
| --- | --- | --- |
| the module path `providers/<name>/tck` | which of `make e2e` and `make tck` runs a suite | `make e2e` runs the conformance suites, and a red e2e build means two different things |
| `//go:build tck` on the suite file | keeps the suite out of any **untagged** build | `make test`, and any bare `go test ./...`, start a Docker stack |

The corollary is counter-intuitive enough to state: **a tag is not an exclusion in this repository**,
and both adoptions were in fact running, red, on every pull request while carrying one. The usual
objection to a build tag — that it takes the suite out of compilation, which Appendix F asks against
— is answered by `make e2e`'s second command building it. Each adoption also carries an untagged test
that fails if nothing in the module reaches `tck.Run`, because a conformance module whose tests have
stopped running the suite makes `make tck` green by running nothing.

The **default build** runs this module's own tests and nothing else: the three self-tests below, the
unit tests over configuration validation, capability gating and extension mounting, and
`httpcontrol_internal_test.go`, which pins the three rules in `control-api.yaml` that constrain the
*sequence* of control calls rather than any single call. None needs Docker; all finish in about a
second.

## Extending it

A provider often has behaviour the specification does not describe and cannot — flagd's `fractional`
targeting, a vendor's segment rules. Those scenarios still need a provider registered per scenario, a
backend reset between them and the event plumbing this suite already owns, so they run *in* the suite
rather than beside it:

```go
tck.Run(t,
	// ... name, provider factory and capabilities as above ...
	tck.WithFeatures(os.DirFS("testdata/tck-extensions")),
	tck.WithSteps(func(ctx *godog.ScenarioContext) {
		ctx.Step(`^the fractional bucket for "([^"]*)" is "([^"]*)"$`, theBucketIs)
	}),
)
```

`tck.WithFeatures` takes any `fs.FS`; every `.feature` file in it is picked up, and a filesystem
holding none fails the own tests rather than quietly running the canonical suite alone. Your
scenarios run apart from the canonical ones and are reported as the own tests (see [When a run
passes](#when-a-run-passes)). `tck.WithSteps` is called for each of them after the TCK's own step
definitions, so an extension step sees the same scenario context; its steps and hooks never reach a
canonical scenario. It reaches the provider under test through **`tck.ClientFromContext(ctx)`** — the provider is
registered under a suite-scoped domain the adopter never names, and a step that built a client of its
own would be testing a different provider.

Extension features mount under an `extensions/` prefix while the suite runs and the canonical ones
keep their `gherkin/` paths; [Appendix F prescribes that partition][appendix-f-extending] and the
rules that come with it. Both options are optional.

### Selecting extension scenarios

One directory of extension features often has to serve two suites that cannot both run all of it — a
provider with an RPC mode and an in-process mode, a targeting dialect only the newer backend speaks.
`tck.WithIncludeTags` and `tck.WithExcludeTags` select among them by Gherkin tag:

```go
tck.Run(t,
	// ... name, provider factory and capabilities as above ...
	tck.WithFeatures(os.DirFS("testdata/tck-extensions")),
	tck.WithIncludeTags("@rpc"),
	tck.WithExcludeTags("@fractional-v1"),
)
```

Four things to know, because the quiet failure here is a scenario left out of a run that reports
green:

- **An include set is a filter, not a hint.** Name anything in `tck.WithIncludeTags` and an extension
  scenario carrying none of those tags is skipped — **including an untagged one**. The forgiving
  reading would run a mode-specific scenario in the wrong mode the first time someone forgot a tag.
  Naming nothing, the default, selects every extension scenario.
- **Excluding wins.** A scenario carrying an excluded tag is skipped even when it carries an included
  one, so a scenario parked by an exclusion does not come back when the include set grows.
- **The canonical scenarios are exempt.** This selects among *your* extension scenarios only.
  Appendix F's scenarios are the conformance result, and a suite able to filter them would publish a
  narrower run under the same name. Use `tck.WithCapabilities` for those.
- **A capability tag is refused**, as a configuration error rather than a conformance result, so this
  selection can never skip what [Declaring capabilities](#declaring-capabilities) already gates. A
  malformed tag, and a tag named as both included and excluded, are refused the same way — at suite
  start, so a misconfiguration is one clean failure rather than a silently empty run.

Each skip reports the tag that caused it, next to the result.

## Go-specific notes

### The spec module

The Gherkin, the canonical flag set and the control API arrive as an ordinary dependency on [the
spec's assets module][assets], which documents itself: why Go consumes it as a module where the other
three languages use a submodule, what a version bump means for a suite that can go red without
anything changing on your side, the shape of its release tag, and — worth reading before you seed a
backend — the properties of the canonical flag set that a seeding step is most likely to break.

Nothing is copied and nothing is generated here: `assets.go` reads the embedded files straight out of
the dependency, so the revision this suite conforms to is the version in `go.mod` and nothing else,
and an adopter needs no submodule of their own.

What follows from that is this repository's rather than the assets module's: **the pin cannot
silently go stale**, which [Appendix F names as a hazard three of four implementations had][appendix-f-impl]
and one of them hit. There is no working tree of the Gherkin to update, and the pinned version
resolves from a read-only module cache verified against `go.sum` before a scenario is collected.

```console
cd tools/tck
go get github.com/open-feature/spec/specification/assets/provider-tck@<commit-or-tag>
```

Until the spec publishes a release, the pin is a pseudo-version naming the exact commit.

### Three places the shared Gherkin needed a decision

Each is documented where it is implemented; the short form, because a reader of a failure message
wants it:

- **"no exception should have been thrown" means nothing panicked.** Go has no exceptions, and the
  `error` an evaluation returns is not one — an errored evaluation correctly returns the code default
  *alongside* a non-nil error. The returned errors that do count are the lifecycle calls': `Init`'s,
  which is what the other languages' `initialize()` throws to say the provider never reverted to its
  uninitialised state, and `ShutdownWithContext`'s.
- **The shutdown steps call `openfeature.StateHandler` directly**, on the instance the scenario
  registered, never through the SDK: replacing the provider would test the SDK's bookkeeping, and the
  SDK compares providers with `reflect.DeepEqual` unless they are pointers, so re-registering the
  same one may be judged no change and initialise nothing. Each direct call is bounded by
  `tck.WithReadyTimeout` (`state.go`, `provider.go`).
- **Providers are registered under a suite-scoped domain, not a per-scenario one.** Registering in a
  domain replaces and shuts down the previous provider, so a fresh domain per scenario would leak a
  connection per scenario for any provider holding one.

### One module, container harness included

The Compose harness is in package `tck` rather than in a `tools/tck/compose` beside it, so an adopter
has one import path and one version to track. The cost is worth naming: `testcontainers-go` and
`docker/compose` are ordinary dependencies of the package, so a provider with no container to start —
in-memory, environment-variable, file-based — still takes those `go.sum` entries and the ~40
transitive pins behind them. It compiles nothing it does not import, and this is a test-only module
that no application binary links, so the cost is confined to `go test` of an adopting module.

The split was weighed and declined: a second module needs its own version and release-please entry,
and a home for `BackendEndpoint` that both modules can see — which is this package, so the second
module would import the first and buy nothing but a second coordinate to publish.

## Conformance reports

Set `TCK_REPORT_DIR` and each suite writes two files: an envelope at `<dir>/<name>.json` conforming
to the [report schema][report-schema], and the results it references at `<dir>/<name>.ndjson`, a
[Cucumber Messages][cucumber-messages] stream. A relative directory is relative to the package's. For one directory over
all the modules `make tck` runs, pass an absolute one: `TCK_REPORT_DIR=$PWD/reports make tck`.

```console
$ cd tools/tck
$ TCK_REPORT_DIR=./reports go test -run TestInMemoryProvider .
$ jq . reports/in-memory.json
{
  "schemaVersion": "1",
  "provider": { "name": "InMemoryProvider", "language": "go", "configuration": "in-memory" },
  "sdk": { "name": "github.com/open-feature/go-sdk", "version": "v1.20.0" },
  "tck": {
    "implementation": "go-sdk-contrib/tools/tck",
    "version": "0.1.0",
    "specRevision": "10b1a610ed0afe6bf0e38b441d7362f5a76cb47d",
    "specRelease": "specification/assets/provider-tck/v0.1.0"
  },
  "backend": {
    "description": "the Go SDK's memprovider.InMemoryProvider, rebuilt per scenario",
    "backendType": "in-process"
  },
  "declaration": {
    "declared": ["@disabled-flags", "@fully-typed-values", "@large-integers", "@object", "@standard-reasons", "@string-typing", "@variants"]
  },
  "verdict": { "conformance": "passed" },
  "results": {
    "format": "cucumber-messages",
    "formatVersion": "34.2.1",
    "location": "in-memory.ndjson",
    "digest": "sha256:3762a1175f7d5ebeb543d0e7695d9ce7f6d7abe4111e2c2219b9433d6f063fed"
  }
}
```

The envelope says what was tested, what the provider claims and whether the run passed; it does not
contain the results, because a Messages stream carries the feature sources and a consumer deciding
whether it cares about a report should not have to fetch a whole run to find out. `results.digest`
covers the payload byte for byte.

`verdict` holds the [two results](#when-a-run-passes) as the test command reached them: `conformance`,
and `ownTests` when the suite configures extension feature files, even if none loads or none is
found; steps alone test nothing, so then it is left out. They are stated because the results cannot always show
them: an extension file that does not load leaves no scenario behind.
`knownDeviations` carries each current entry with the `capability` or the `scenario` it names; an
outdated one is left out.

`TCK_REPORT_DIR` is an environment variable rather than an option so that emitting a report is a
property of the run and not of the code: CI sets it, a developer does not, and no adopter edits a
line to publish one. Unset means no report, which is not an error. It selects an **output** and is
not a run gate.

Several suites write their own pair of files each, named after `tck.WithName` with anything but
letters, digits, `.`, `-` and `_` made a hyphen. The names have to stay different: within one test
binary a second suite for the same file is refused, but the test binaries of different modules
writing into one directory cannot see each other, so give their suites different names. The two
files are written under temporary names and renamed, the envelope last, so a `<name>.json` that is
there is complete.

Two adjacent fields mean different things. `provider.configuration` is the provider's own mode —
which of several materially different configurations was tested — and comes from `tck.WithName`.
`backend.backendType` is how the suite drove the backend, and comes from the control's own
`BackendType()`, `custom` when it has none. The backend's named flag configuration,
`tck.WithBackendConfiguration`, does not appear in a report at all.

### When no report is written

A failed scenario is in the report. A partial run is not: if a scenario that should have run did not,
say under a `go test -run` selector, or if the run has no result, as when the backend never starts or
a run-integrity check fails, the suite writes nothing. Nor does it when the test that called
`tck.Run` was failed outside the scenarios, since both results could then say passed for a command
that failed. It removes what an earlier run left under its
name before it does anything else, so a suite that ran never leaves an older report behind. One that
`-run` leaves out altogether is not run and touches nothing. A report with no `failed` in its
`verdict` means the command passed.

The stream shows each scenario with the outcome the suite counted. The canonical scenarios and the
own tests are two godog runs; their streams are joined into one, and the second run's ids carry the
prefix `own-`. A capability-gated scenario is in it as `SKIPPED` with its reason, and so is one the
suite's tags leave out, a whole feature file of them included.

### Why Cucumber Messages, and why this exists in Go first

Messages already specifies the per-scenario outcome, the tags, the executed feature source and the
identity of a Scenario Outline row; restating them in the report schema would have meant versioning
them and giving the same fact two places to disagree. Reading them needs no bespoke tooling — every
scenario is a `pickle`, every result a `testCase` with one `testStepFinished` per step, and a
scenario's outcome is the most severe of its step results.

The row identity matters more than it looks. `feature` and `name` together do not identify a result:
the type-mismatch matrix in `errors.feature` is eight rows sharing one name. A pickle's
`astNodeIds` end with the id of the `Examples` table row it was expanded from and the stream carries
the `gherkinDocument` those ids belong to, so the row is recoverable from the stream alone — and a
*skipped* row is identified the same way, which matters because the capability gate stops a scenario
before its first step.

**Go is the language that needed this most**, because godog counts a capability-gated skip in its
**passed** tally. Appendix F is unambiguous that such a scenario is reported as skipped with its
reason and never as passed. The suite prints its own tally for that reason, and the report accounts
for every scenario with the reason in `testStepResult.message`.

godog ships no Messages formatter — it registers `cucumber`, `events`, `junit`, `pretty` and
`progress` — so [`messages.go`](./messages.go) is one, registered through the public `godog.Format`
plugin interface. Its JUnit output was not a usable fallback: a gated skip comes out as
`skipped="0"` on the suite, in a non-standard `<error type="skipped">` element, with the step text
where the skip reason should be. That is not incidental. godog's formatter *events* report a gated
scenario correctly, as `Skipped` for every step; its internal *storage* additionally holds a `FAILED`
result for the first step, which is what the built-in formatters read. A formatter built on the
events is right for the same reason the built-in ones are wrong. One thing the interface cannot
supply: `Skipped(pickle, step, definition)` carries no error, so the gating capability comes from the
gate itself and lands in `TestStepResult.message`.

### What identifies a report

`tck.specRevision` is the open-feature/spec commit the assets came from and `tck.specRelease` the
tag of the assets module at it, both from [`revision.go`](./revision.go). They are written by hand,
because a library package's test binary carries no module build information and the TCK always runs
inside one; `TestSpecRevisionIsRecorded` compares them with the pin in [`go.mod`](./go.mod).
`tck.version` is the release-please constant in [`version.go`](./version.go), and `sdk.version` comes
from `go list -m` in the package under test. Where the go command cannot say, the suite fails rather
than write a report without it.

`provider.name` is what the provider reports through its own metadata, not `tck.WithName`, which is
chosen to read well in a failure message and is therefore the *configuration*. No standard results
format has a slot for the subject under test — Messages records the runner, the runtime and the
machine — which is why the envelope has to name it. `declaration.declared` stays in the envelope
because it is an *input* to reading the results rather than a summary of them: a `SKIPPED` scenario
says the question was not put, with the reason beside it, and the declaration says what was claimed.

## The self-tests

Three suites run against providers from the SDK itself. They need no Docker and finish in
milliseconds, which makes them the fast canary: when a change breaks both these and a containerised
provider suite, these point at the TCK rather than at a provider.

| Suite | Subject | Why |
| --- | --- | --- |
| `TestInMemoryProvider` | `memprovider.InMemoryProvider` | reference adoption for a backend-less provider |
| `TestControllableProvider` | the provider of `tck.InProcessControl` | the only one claiming `@lifecycle`; also the test of `InProcessControl` |
| `TestMultiProvider` | `multi.Provider` wrapping **one** child | delegation must be transparent, and one child makes any difference from the suite above attributable to the multi-provider alone |

All three pass every basic scenario, as Appendix F asks of a TCK's own self-tests. What they leave
unclaimed follows from `memprovider` rather than from the suite. Only `TestControllableProvider`
claims `@lifecycle`: `memprovider` has no lifecycle of its own, and `TestMultiProvider` leaves it out
on purpose (`selftest_multiprovider_test.go` says why). None claims
`@numeric-coercion`, because `memprovider` type-asserts rather than converts and so refuses `10.0` as
an integer as readily as `0.5`. All three claim `@string-typing` **and** `@fully-typed-values`, which
is that same type assertion paying off rather than costing: a boolean, a number or a structure asked
for through the string accessor is refused rather than formatted. The split between those two tags is
about backends that keep floats and structures as text, which no in-memory flag set is — it holds Go
values, so there is no text representation for either to be mistaken for.

`TestInMemoryProvider` claims `@events` and `@configuration-change` through the provider's
`UpdateFlags`, which emits the event [Appendix A][appendix-a] requires.

All three claim `@disabled-flags` since go-sdk v1.19.0, which carries the fix ([go-sdk#552][gosdk-552],
fixed by go-sdk#574): a disabled flag used to come back with the caller's default *and* a `GENERAL`
error.

The flag set they are seeded from is decoded from the specification's `canonical-flags.json` rather
than transcribed, keeping the type each number was written with — `10` an `int64` flag and `10.0` a
`float64` one, the distinction `encoding/json` would erase and the lossless-coercion scenario rests
on.

## Known gaps

The suite's gaps affect every language equally and are listed in [Appendix F's open
questions][appendix-f-gaps] — evaluation-context passthrough beyond the targeting key, per-flag
control operations, `@stale` never exercised without containers, caching, hooks and flag metadata,
and the unfinished coverage of the numbered requirements.

One consequence is this repository's: `providers/flagd/tck` does not turn flagd's RPC LRU cache off,
so the suite really does run against a caching provider while asserting `STATIC` everywhere, and
passes only because the canonical set respects the appendix's constraint that no scenario evaluates
the same flag twice without a configuration change between. The configuration-change scenario
already depends on cache invalidation working, without saying so.

[appendix-a]: https://github.com/open-feature/spec/blob/main/specification/appendix-a-included-utilities.md
[assets]: https://github.com/open-feature/spec/blob/main/specification/assets/provider-tck/README.md
[appendix-f]: https://github.com/open-feature/spec/blob/main/specification/appendix-f-provider-conformance.md
[appendix-f-passes]: https://github.com/open-feature/spec/blob/main/specification/appendix-f-provider-conformance.md#when-a-run-passes
[appendix-f-caps]: https://github.com/open-feature/spec/blob/main/specification/appendix-f-provider-conformance.md#capabilities
[appendix-f-ci]: https://github.com/open-feature/spec/blob/main/specification/appendix-f-provider-conformance.md#running-the-suite-in-ci
[appendix-f-control]: https://github.com/open-feature/spec/blob/main/specification/appendix-f-provider-conformance.md#the-control-api
[appendix-f-deviations]: https://github.com/open-feature/spec/blob/main/specification/appendix-f-provider-conformance.md#known-deviations
[appendix-f-extending]: https://github.com/open-feature/spec/blob/main/specification/appendix-f-provider-conformance.md#extending-the-suite
[appendix-f-gaps]: https://github.com/open-feature/spec/blob/main/specification/appendix-f-provider-conformance.md#open-questions
[appendix-f-impl]: https://github.com/open-feature/spec/blob/main/specification/appendix-f-provider-conformance.md#implementing-the-suite-in-a-language
[appendix-f-nobackend]: https://github.com/open-feature/spec/blob/main/specification/appendix-f-provider-conformance.md#providers-with-no-backend
[control-api]: https://github.com/open-feature/spec/blob/main/specification/assets/provider-tck/openapi/control-api.yaml
[cucumber-messages]: https://github.com/cucumber/messages
[report-schema]: https://github.com/open-feature/spec/blob/main/specification/assets/provider-tck/report/conformance-report.schema.json
[gosdk-552]: https://github.com/open-feature/go-sdk/issues/552
[tracking]: https://github.com/open-feature/spec/issues/417
