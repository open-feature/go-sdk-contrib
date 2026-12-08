# Flagd Provider

This provider is designed to use flagd's [evaluation protocol](https://github.com/open-feature/schemas/blob/main/protobuf/schema/v1/schema.proto), or locally evaluate flags defined in a flagd [flag definition](https://github.com/open-feature/schemas/blob/main/json/flagd-definitions.json).

## Installation

Use the latest flagd release with [OpenFeature Go SDK](https://github.com/open-feature/go-sdk)

```sh
go get github.com/open-feature/go-sdk-contrib/providers/flagd
go get github.com/open-feature/go-sdk
```

The flagd provider can operate in two modes: [RPC](#remote-resolver-rpc) (evaluation takes place in flagd, via gRPC calls) or [in-process](#in-process-resolver) (evaluation takes place in-process, with the provider getting a ruleset from a compliant sync-source).

### Remote resolver (RPC)

This is the default mode of operation of the provider.
In this mode, provider communicates with [flagd](https://github.com/open-feature/flagd) via the gRPC protocol.
Flag evaluations take place remotely at the connected flagd instance.

To use in this mode, set the provider to the `openfeature` global singleton as shown below (using default values which align with those of `flagd`)

```go
provider, err := flagd.NewProvider()
openfeature.SetProvider(provider)
```  

### In-process resolver

This mode performs flag evaluations locally (in-process).
Flag configurations for evaluation are obtained via gRPC protocol using [sync protobuf schema](https://buf.build/open-feature/flagd/file/main:sync/v1/sync_service.proto) service definition.

Consider following example to create a `FlagdProvider` with in-process evaluations,

```go
provider, err := flagd.NewProvider(flagd.WithInProcessResolver())
openfeature.SetProvider(provider)
```

In the above example, in-process handlers attempt to connect to a sync service on address `localhost:8015` to obtain [flag definitions](https://github.com/open-feature/schemas/blob/main/json/flagd-definitions.json).

#### Custom sync provider

In-process resolver can also be configured with a custom sync provider to change how the in-process resolver fetches flags.
The custom sync provider must implement the [sync.ISync interface](https://github.com/open-feature/flagd/blob/main/core/pkg/sync/isync.go). Optional URI can be provided for the custom sync provider.  
The custom sync provider can implement the _sync.Shutdowner_ interface from [service](https://github.com/open-feature/go-sdk-contrib/blob/main/providers/flagd/pkg/service/in_process/service.go).

```go
var syncProvider sync.ISync = MyAwesomeSyncProvider{}

provider, err := flagd.NewProvider(
        flagd.WithInProcessResolver(),
        flagd.WithCustomSyncProvider(syncProvider),
)
openfeature.SetProvider(provider)
```

```go
var syncProvider sync.ISync = MyAwesomeSyncProvider{}
var syncProviderUri string = "myawesome://sync.uri"

provider, err := flagd.NewProvider(
        flagd.WithInProcessResolver(),
        flagd.WithCustomSyncProviderAndUri(syncProvider, syncProviderUri),
)
openfeature.SetProvider(provider)
```

> [!IMPORTANT]
> Note that the in-process resolver can only use a single flag source.
> If multiple sources are configured then only one would be selected based on the following order of preference:
>   1. Custom sync provider
>   2. gRPC

#### Custom evaluator (experimental)

By default, the in-process and file resolvers evaluate flags with flagd/core's JSON evaluator.
`flagd.WithEvaluator` replaces it with another implementation of [`flagdapi.Evaluator`](../../tools/flagd-api), mirroring the experimental `evaluator` option of the Java flagd provider.
The option only applies to the in-process and file resolvers; the RPC resolver ignores it.

```go
provider, err := flagd.NewProvider(
        flagd.WithInProcessResolver(),
        flagd.WithEvaluator(myEvaluator),
)
openfeature.SetProvider(provider)
```

The evaluator owns its flag storage: the provider passes the flag configuration JSON of every sync to `SetFlagsAndGetChangedKeys` and emits `PROVIDER_CONFIGURATION_CHANGED` with the returned keys.
The interface uses only builtin types, so an evaluator does not need to import `flagd-api`, this provider or flagd/core to implement it.
See the [flagd-api README](../../tools/flagd-api/README.md) for the conventions on reasons, error codes and metadata.

For example, the Go adapter of [flagd-evaluator](https://github.com/open-feature/flagd-evaluator) (`github.com/open-feature/flagd-evaluator/go/flagdcore`, not released yet) is being built to implement this interface.

> [!WARNING]
> This option is experimental and may change in future versions.

### File mode

This mode obtains the flag configurations from a local file and performs flag evaluations locally.

```go
provider, err := flagd.NewProvider(
        flagd.WithFileResolver(),
        flagd.WithOfflineFilePath(OFFLINE_FLAG_PATH),
)
openfeature.SetProvider(provider)
```

The provider polls the file for changes every 5 seconds by default; use `flagd.WithOfflinePollMs` (or `FLAGD_OFFLINE_POLL_MS`) to change the interval.
This mode is useful for local development, tests and offline applications.

## Configuration options

Configuration can be provided as constructor options or as environment variables, where constructor options having the highest precedence.

| Option name                                              | Environment variable name      | Type & supported value      | Default   | Compatible resolver |
|----------------------------------------------------------|--------------------------------|-----------------------------|-----------|---------------------|
| WithHost                                                 | FLAGD_HOST                     | string                      | localhost | rpc & in-process    |
| WithPort                                                 | FLAGD_PORT (rpc), FLAGD_SYNC_PORT or FLAGD_PORT (in-process) | number | 8013 (rpc), 8015 (in-process) | rpc & in-process |
| WithTargetUri                                            | FLAGD_TARGET_URI               | string                      | ""        | in-process          |
| WithTLS                                                  | FLAGD_TLS                      | boolean                     | false     | rpc & in-process    |
| WithSocketPath                                           | FLAGD_SOCKET_PATH              | string                      | ""        | rpc & in-process    |
| WithCertificatePath                                      | FLAGD_SERVER_CERT_PATH         | string                      | ""        | rpc & in-process    |
| WithLRUCache<br/>WithBasicInMemoryCache<br/>WithoutCache | FLAGD_CACHE                    | string (lru, mem, disabled) | lru       | rpc                 |
| WithEventStreamConnectionMaxAttempts                     | FLAGD_MAX_EVENT_STREAM_RETRIES | int                         | 5         | rpc                 |
| WithOfflineFilePath                                      | FLAGD_OFFLINE_FLAG_SOURCE_PATH | string                      | ""        | file                |
| WithOfflinePollMs                                        | FLAGD_OFFLINE_POLL_MS          | int                         | 5000      | file                |
| WithProviderID                                           | FLAGD_SOURCE_PROVIDER_ID       | string                      | ""        | in-process          |
| WithSelector                                             | FLAGD_SOURCE_SELECTOR          | string                      | ""        | in-process          |
| WithStreamDeadline                                       | FLAGD_STREAM_DEADLINE_MS       | int                         | 600000    | rpc & in-process    |
| WithKeepAliveTime                                        | FLAGD_KEEP_ALIVE_TIME_MS       | long                        | 0         | rpc & in-process    |
| WithContextEnricher                                      | -                              | function                    | identity  | in-process          |

> **Note:** For the in-process resolver, `FLAGD_SYNC_PORT` takes priority over `FLAGD_PORT`. The `FLAGD_PORT` environment variable is still supported for backwards compatibility. 

### Overriding behavior

By default, the flagd provider will read non-empty environment variables to set its own configuration with the lowest priority.
Use the `flagd.FromEnv()` option to give environment variables a higher priority.

In the event that another configuration option is passed to the `flagd.NewProvider()` method, such as `flagd.WithPort(8013)` then priority is decided by the order in which the options are passed to the constructor from lowest to highest priority.

e.g. below the values set by `FromEnv()` overwrite the value set by `WithHost("localhost")`.
```go
provider, err := flagd.NewProvider(
        flagd.WithHost("localhost"),
        flagd.FromEnv(),
)
openfeature.SetProvider(provider)
```

### Caching

The provider attempts to establish a connection to flagd's event stream (up to 5 times by default).
If the connection is successful and caching is enabled each flag returned with reason `STATIC` is cached until an event is received concerning the cached flag (at which point it is removed from cache).

On invocation of a flag evaluation (if caching is available) an attempt is made to retrieve the entry from cache, if found the flag is returned with reason `CACHED`.
By default, the provider is configured to use LRU caching with up to 1000 entries.
This can be changed through constructor option or environment variable `FLAGD_MAX_CACHE_SIZE`

### Target URI Support (gRPC name resolution)

The `TargetUri` is meant for gRPC custom name resolution (default is `dns`), this allows users to use different
resolution method e.g. `xds`. Currently, we are supporting all [core resolver](https://grpc.io/docs/guides/custom-name-resolution/)
and one custom resolver for `envoy` proxy resolution. For more details, please refer the
[RFC](https://github.com/open-feature/flagd/blob/main/docs/reference/specifications/proposal/rfc-grpc-custom-name-resolver.md) document.

```go
provider, err := flagd.NewProvider(
        flagd.WithInProcessResolver(),
        flagd.WithTargetUri("envoy://localhost:9211/test.service"),
)
openfeature.SetProvider(provider)
```

### gRPC DialOptions override

The `GrpcDialOptionsOverride` is meant for connection of the in-process resolver to a Sync API implementation on a host/port,
that might require special credentials or headers.

```go
creds := customSync.CreateCredentials(...)

dialOptions := []grpc.DialOption{
        grpc.WithTransportCredentials(creds.TransportCredentials()),
        grpc.WithPerRPCCredentials(creds.PerRPCCredentials()),
        grpc.WithAuthority(...),
    }

provider, err := flagd.NewProvider(
        flagd.WithInProcessResolver(),
        flagd.WithHost("example.com/flagdSyncApi"), flagd.WithPort(443),
        flagd.WithGrpcDialOptionsOverride(dialOptions),
)
openfeature.SetProvider(provider)
```

### Context enrichment

In in-process mode flagd sends a `sync-context` (also referred to as sync-metadata) alongside the flag configuration.
The provider registers a hook that mixes this data into every flag evaluation, so targeting rules can use values that
are configured in flagd rather than supplied by the application.

The `WithContextEnricher` option controls how the raw sync-context is turned into an evaluation context.
It runs once per received sync payload - not once per evaluation - and by default uses the payload in its entirety.

```go
provider, err := flagd.NewProvider(
        flagd.WithInProcessResolver(),
        flagd.WithContextEnricher(func(syncContext map[string]any) *openfeature.EvaluationContext {
            // only forward the fields the application cares about
            evaluationContext := openfeature.NewTargetlessEvaluationContext(map[string]any{
                "scope": syncContext["scope"],
            })

            return &evaluationContext
        }),
)
openfeature.SetProvider(provider)
```

Values coming from the sync-context take precedence over values of the same name in the evaluation context supplied by
the application, matching the hook precedence defined by the OpenFeature specification.
Before the first sync payload arrives, and for the rpc and file resolvers, the evaluation context is left untouched.

## Supported Events

The flagd provider emits `PROVIDER_READY`, `PROVIDER_ERROR` and `PROVIDER_CONFIGURATION_CHANGED` events.

| SDK event                        | Originating action in flagd                                                     |
|----------------------------------|---------------------------------------------------------------------------------|
| `PROVIDER_READY`                 | The streaming connection with flagd has been established.                       |
| `PROVIDER_ERROR`                 | The streaming connection with flagd has been broken.                            |
| `PROVIDER_CONFIGURATION_CHANGED` | A flag configuration (default value, targeting rule, etc) in flagd has changed. |

For general information on events, see the [official documentation](https://openfeature.dev/docs/reference/concepts/events).

## Flag Metadata

The flagd provider currently support following flag evaluation metadata,

| Field        | Type   | Value                                               |
|--------------|--------|-----------------------------------------------------|
| `scope`      | string | "selector" set for the associated source in flagd   |
| `providerID` | string | "providerID" set for the associated source in flagd |

## Selector Handling

When using the in-process resolver with a gRPC sync source, the provider supports filtering flag configurations using a selector. The selector can be configured using the `WithSelector` option or the `FLAGD_SOURCE_SELECTOR` environment variable.

### Header-based Selector (Recommended)

The provider now sends the selector as a `flagd-selector` gRPC metadata header when communicating with flagd sync services. This approach is consistent with how selectors are handled across all flagd services (sync, evaluation, and OFREP).

```go
provider, err := flagd.NewProvider(
    flagd.WithInProcessResolver(),
    flagd.WithSelector("source=database,app=myapp"),
)
```

### Backward Compatibility

For backward compatibility with older flagd versions, the provider continues to include the selector in the gRPC request fields alongside the header. This dual approach ensures compatibility during the migration period until all flagd instances are updated.

## Logging

If not configured, logging falls back to the standard Go log package at error level only.

In order to avoid coupling to any particular logging implementation, the provider uses the structured logging [logr](https://github.com/go-logr/logr)
API. This allows integration to any package that implements the layer between their logger and this API.
Thankfully, there is already [integration implementations](https://github.com/go-logr/logr#implementations-non-exhaustive)
for many of the popular logger packages.

```go
var l logr.Logger
l = integratedlogr.New() // replace with your chosen integrator

provider, err := flagd.NewProvider(flagd.WithLogger(l)) // set the provider's logger
```

[logr](https://github.com/go-logr/logr) uses incremental verbosity levels (akin to named levels but in integer form).
The provider logs `warning` at level `0`, `info` at level `1` and `debug` at level `2`. Errors are always logged.

## Flagd End-to-End Testing

To run the end-to-end (e2e) tests for the flagd provider, follow these steps:

1. Initialize the `go.work` file in the root directory by running the following command:

```sh
go work init
```

2. Add the necessary modules to the workspace:

```sh
go work use
```

3. Navigate to the `providers/flagd/e2e` directory.

4. Build the tests:

```sh
go build -tags=e2e
```

5. Run the tests:

```sh
go test -tags=e2e
```

## License

Apache 2.0 - See [LICENSE](./../../LICENSE) for more information.
