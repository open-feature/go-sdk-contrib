package flagd

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/go-logr/logr"
	"github.com/open-feature/flagd/core/pkg/sync"
	"github.com/open-feature/go-sdk-contrib/providers/flagd/internal/cache"
	"github.com/open-feature/go-sdk-contrib/providers/flagd/internal/logger"
	process "github.com/open-feature/go-sdk-contrib/providers/flagd/pkg/service/in_process"
	flagdapi "github.com/open-feature/go-sdk-contrib/tools/flagd-api"
	of "github.com/open-feature/go-sdk/openfeature"
	"google.golang.org/grpc"
)

type ResolverType string

// Naming and defaults must comply with flagd environment variables
const (
	// DefaultRetryBackoffMs is the default initial backoff duration for stream retry
	DefaultRetryBackoffMs = process.DefaultRetryBackoffMs
	// DefaultRetryBackoffMaxMs is the default maximum backoff duration for stream retry
	DefaultRetryBackoffMaxMs            = process.DefaultRetryBackoffMaxMs
	defaultMaxCacheSize          int    = 1000
	defaultRpcPort               uint16 = 8013
	defaultInProcessPort         uint16 = 8015
	defaultMaxEventStreamRetries        = 5
	defaultTLS                   bool   = false
	defaultCache                        = cache.LRUValue
	defaultHost                         = "localhost"
	defaultResolver                     = rpc
	// defaultGracePeriod is the default time window (in seconds) for the transition from stale to error state
	defaultGracePeriod      = 10
	defaultFatalStatusCodes = ""
	defaultInitDeadlineMs   = 500
	defaultStreamDeadlineMs = 600000
	defaultKeepAliveMs      = 0
	defaultOfflinePollMs    = 5000

	rpc       ResolverType = "rpc"
	inProcess ResolverType = "in-process"
	file      ResolverType = "file"

	flagdHostEnvironmentVariableName                  = "FLAGD_HOST"
	flagdPortEnvironmentVariableName                  = "FLAGD_PORT"
	flagdSyncPortEnvironmentVariableName              = "FLAGD_SYNC_PORT"
	flagdTLSEnvironmentVariableName                   = "FLAGD_TLS"
	flagdSocketPathEnvironmentVariableName            = "FLAGD_SOCKET_PATH"
	flagdServerCertPathEnvironmentVariableName        = "FLAGD_SERVER_CERT_PATH"
	flagdCacheEnvironmentVariableName                 = "FLAGD_CACHE"
	flagdMaxCacheSizeEnvironmentVariableName          = "FLAGD_MAX_CACHE_SIZE"
	flagdMaxEventStreamRetriesEnvironmentVariableName = "FLAGD_MAX_EVENT_STREAM_RETRIES"
	flagdResolverEnvironmentVariableName              = "FLAGD_RESOLVER"
	flagdSourceProviderIDEnvironmentVariableName      = "FLAGD_PROVIDER_ID"
	flagdSourceSelectorEnvironmentVariableName        = "FLAGD_SOURCE_SELECTOR"
	flagdOfflinePathEnvironmentVariableName           = "FLAGD_OFFLINE_FLAG_SOURCE_PATH"
	flagdOfflinePollMsEnvironmentVariableName         = "FLAGD_OFFLINE_POLL_MS"
	flagdTargetUriEnvironmentVariableName             = "FLAGD_TARGET_URI"
	flagdGracePeriodVariableName                      = "FLAGD_RETRY_GRACE_PERIOD"
	flagdRetryBackoffMsVariableName                   = "FLAGD_RETRY_BACKOFF_MS"
	flagdRetryBackoffMaxMsVariableName                = "FLAGD_RETRY_BACKOFF_MAX_MS"
	flagdFatalStatusCodesVariableName                 = "FLAGD_FATAL_STATUS_CODES"
	flagdDeadlineMsEnvironmentVariableName            = "FLAGD_DEADLINE_MS"
	flagdStreamDeadlineMsEnvironmentVariableName      = "FLAGD_STREAM_DEADLINE_MS"
	flagdKeepAliveTimeMsEnvironmentVariableName       = "FLAGD_KEEP_ALIVE_TIME_MS"
)

type ProviderConfiguration struct {
	Cache                            cache.Type
	CertPath                         string
	EventStreamConnectionMaxAttempts int
	Host                             string
	MaxCacheSize                     int
	OfflineFlagSourcePath            string
	OfflinePollMs                    int
	OtelIntercept                    bool
	Port                             uint16
	TargetUri                        string
	Resolver                         ResolverType
	ProviderId                       string
	Selector                         string
	SocketPath                       string
	Tls                              bool
	CustomSyncProvider               sync.ISync
	CustomSyncProviderUri            string
	GrpcDialOptionsOverride          []grpc.DialOption
	ContextEnricher                  ContextEnricher
	RetryGracePeriod                 int
	RetryBackoffMs                   int
	RetryBackoffMaxMs                int
	FatalStatusCodes                 []string
	DeadlineMs                       int
	StreamDeadlineMs                 int
	KeepAliveTime                    int64
	Evaluator                        flagdapi.Evaluator

	log logr.Logger
}

func newDefaultConfiguration(log logr.Logger) *ProviderConfiguration {
	p := &ProviderConfiguration{
		Cache:                            defaultCache,
		EventStreamConnectionMaxAttempts: defaultMaxEventStreamRetries,
		Host:                             defaultHost,
		log:                              log,
		MaxCacheSize:                     defaultMaxCacheSize,
		OfflinePollMs:                    defaultOfflinePollMs,
		Resolver:                         defaultResolver,
		Tls:                              defaultTLS,
		ContextEnricher: func(contextValues map[string]any) *of.EvaluationContext {
			evaluationContext := of.NewTargetlessEvaluationContext(contextValues)
			return &evaluationContext
		},
		RetryGracePeriod:  defaultGracePeriod,
		RetryBackoffMs:    DefaultRetryBackoffMs,
		RetryBackoffMaxMs: DefaultRetryBackoffMaxMs,
		DeadlineMs:        defaultInitDeadlineMs,
		StreamDeadlineMs:  defaultStreamDeadlineMs,
		KeepAliveTime:     defaultKeepAliveMs,
	}

	p.updateFromEnvVar()
	return p
}

func NewProviderConfiguration(opts []ProviderOption) (*ProviderConfiguration, error) {

	log := logr.New(logger.Logger{})

	// initialize with default configurations
	providerConfiguration := newDefaultConfiguration(log)

	// explicitly declared options have the highest priority
	for _, opt := range opts {
		opt(providerConfiguration)
	}

	providerConfiguration.updatePortFromEnvVar()

	configureProviderConfiguration(providerConfiguration)

	err := validateProviderConfiguration(providerConfiguration)

	return providerConfiguration, err
}

func configureProviderConfiguration(p *ProviderConfiguration) {
	if len(p.OfflineFlagSourcePath) > 0 && p.Resolver == inProcess {
		p.Resolver = file
	}

	if p.Port == 0 {
		switch p.Resolver {
		case rpc:
			p.Port = defaultRpcPort
		case inProcess:
			p.Port = defaultInProcessPort
		}
	}
}

func validateProviderConfiguration(p *ProviderConfiguration) error {
	// We need a file path for file mode
	if len(p.OfflineFlagSourcePath) == 0 && p.Resolver == file {
		return errors.New("resolver Type 'file' requires a OfflineFlagSourcePath")
	}

	return nil
}

// updateFromEnvVar is a utility to update configurations based on current environment variables
func (cfg *ProviderConfiguration) updateFromEnvVar() {
	if host := os.Getenv(flagdHostEnvironmentVariableName); host != "" {
		cfg.Host = host
	}

	if socketPath := os.Getenv(flagdSocketPathEnvironmentVariableName); socketPath != "" {
		cfg.SocketPath = socketPath
	}

	if certificatePath := os.Getenv(flagdServerCertPathEnvironmentVariableName); certificatePath != "" ||
		strings.ToLower(os.Getenv(flagdTLSEnvironmentVariableName)) == "true" {

		cfg.Tls = true
		cfg.CertPath = certificatePath
	}

	cfg.MaxCacheSize = getIntFromEnvVarOrDefault(flagdMaxCacheSizeEnvironmentVariableName, defaultMaxCacheSize, cfg.log)

	if cacheValue := os.Getenv(flagdCacheEnvironmentVariableName); cacheValue != "" {
		switch cache.Type(cacheValue) {
		case cache.LRUValue:
			cfg.Cache = cache.LRUValue
		case cache.InMemValue:
			cfg.Cache = cache.InMemValue
		case cache.DisabledValue:
			cfg.Cache = cache.DisabledValue
		default:
			cfg.log.Info("invalid cache type configured: %s, falling back to default: %s", cacheValue, defaultCache)
			cfg.Cache = defaultCache
		}
	}

	cfg.EventStreamConnectionMaxAttempts = getIntFromEnvVarOrDefault(
		flagdMaxEventStreamRetriesEnvironmentVariableName, defaultMaxEventStreamRetries, cfg.log)

	if resolver := os.Getenv(flagdResolverEnvironmentVariableName); resolver != "" {
		switch strings.ToLower(resolver) {
		case "rpc":
			cfg.Resolver = rpc
		case "in-process":
			cfg.Resolver = inProcess
		case "file":
			cfg.Resolver = file
		default:
			cfg.log.Info("invalid resolver type: %s, falling back to default: %s", resolver, defaultResolver)
			cfg.Resolver = defaultResolver
		}
	}

	if offlinePath := os.Getenv(flagdOfflinePathEnvironmentVariableName); offlinePath != "" {
		cfg.OfflineFlagSourcePath = offlinePath
	}

	cfg.OfflinePollMs = getIntFromEnvVarOrDefault(
		flagdOfflinePollMsEnvironmentVariableName, defaultOfflinePollMs, cfg.log)

	if providerId := os.Getenv(flagdSourceProviderIDEnvironmentVariableName); providerId != "" {
		cfg.ProviderId = providerId
	}

	if selector := os.Getenv(flagdSourceSelectorEnvironmentVariableName); selector != "" {
		cfg.Selector = selector
	}

	if targetUri := os.Getenv(flagdTargetUriEnvironmentVariableName); targetUri != "" {
		cfg.TargetUri = targetUri
	}

	cfg.RetryGracePeriod = getIntFromEnvVarOrDefault(flagdGracePeriodVariableName, defaultGracePeriod, cfg.log)
	cfg.RetryBackoffMs = getIntFromEnvVarOrDefault(flagdRetryBackoffMsVariableName, DefaultRetryBackoffMs, cfg.log)
	cfg.RetryBackoffMaxMs = getIntFromEnvVarOrDefault(flagdRetryBackoffMaxMsVariableName, DefaultRetryBackoffMaxMs, cfg.log)
	cfg.DeadlineMs = getIntFromEnvVarOrDefault(flagdDeadlineMsEnvironmentVariableName, defaultInitDeadlineMs, cfg.log)
	cfg.StreamDeadlineMs = getIntFromEnvVarOrDefault(
		flagdStreamDeadlineMsEnvironmentVariableName, defaultStreamDeadlineMs, cfg.log)
	cfg.KeepAliveTime = int64(getIntFromEnvVarOrDefault(
		flagdKeepAliveTimeMsEnvironmentVariableName, defaultKeepAliveMs, cfg.log))

	var fatalStatusCodes string
	if envVal := os.Getenv(flagdFatalStatusCodesVariableName); envVal != "" {
		fatalStatusCodes = envVal
	} else {
		fatalStatusCodes = defaultFatalStatusCodes
	}
	if fatalStatusCodes == "" {
		cfg.FatalStatusCodes = []string{}
	} else {
		fatalStatusCodesArr := strings.Split(fatalStatusCodes, ",")
		for i, fatalStatusCode := range fatalStatusCodesArr {
			fatalStatusCodesArr[i] = strings.TrimSpace(fatalStatusCode)
		}
		cfg.FatalStatusCodes = fatalStatusCodesArr
	}
}

// Helper

func getIntFromEnvVarOrDefault(envVarName string, defaultValue int, log logr.Logger) int {
	if valueFromEnv := os.Getenv(envVarName); valueFromEnv != "" {
		intValue, err := strconv.Atoi(valueFromEnv)
		if err != nil {
			log.Error(err,
				fmt.Sprintf("invalid env config for %s provided, using default value: %d",
					envVarName, defaultValue,
				))
		} else {
			return intValue
		}
	}
	return defaultValue
}

// updatePortFromEnvVar updates the port configuration from environment variables.
// For in-process resolver, FLAGD_SYNC_PORT takes priority over FLAGD_PORT (backwards compatibility).
// For rpc resolver, only FLAGD_PORT is used.
func (cfg *ProviderConfiguration) updatePortFromEnvVar() {
	if cfg.Port != 0 {
		// Port is already set, no need to update from env var
		return
	}
	var portS string
	var envVarName string

	if cfg.Resolver == inProcess {
		portS = os.Getenv(flagdSyncPortEnvironmentVariableName)
		envVarName = flagdSyncPortEnvironmentVariableName
	}

	if portS == "" {
		portS = os.Getenv(flagdPortEnvironmentVariableName)
		envVarName = flagdPortEnvironmentVariableName
	}

	if portS != "" {
		port, err := strconv.Atoi(portS)
		if err != nil {
			cfg.log.Error(err,
				fmt.Sprintf(
					"invalid env config for %s provided, using default value: %d or %d depending on resolver",
					envVarName, defaultRpcPort, defaultInProcessPort,
				))
		} else {
			cfg.Port = uint16(port)
		}
	}
}

// ProviderOptions

type ProviderOption func(*ProviderConfiguration)

// WithSocketPath overrides the default hostname and expectPort, a unix socket connection is made to flagd instead
func WithSocketPath(socketPath string) ProviderOption {
	return func(p *ProviderConfiguration) {
		p.SocketPath = socketPath
	}
}

// WithCertificatePath specifies the location of the certificate to be used in the gRPC dial credentials.
// If certificate loading fails insecure credentials will be used instead
func WithCertificatePath(path string) ProviderOption {
	return func(p *ProviderConfiguration) {
		p.CertPath = path
		p.Tls = true
	}
}

// WithPort specifies the port of the flagd server. Defaults to 8013
func WithPort(port uint16) ProviderOption {
	return func(p *ProviderConfiguration) {
		p.Port = port
	}
}

// WithHost specifies the host name of the flagd server. Defaults to localhost
func WithHost(host string) ProviderOption {
	return func(p *ProviderConfiguration) {
		p.Host = host
	}
}

// WithTargetUri specifies the custom gRPC target URI
func WithTargetUri(targetUri string) ProviderOption {
	return func(p *ProviderConfiguration) {
		p.TargetUri = targetUri
	}
}

// WithoutCache disables caching
func WithoutCache() ProviderOption {
	return func(p *ProviderConfiguration) {
		p.Cache = cache.DisabledValue
	}
}

// WithBasicInMemoryCache applies a basic in memory cache store (with no memory limits)
func WithBasicInMemoryCache() ProviderOption {
	return func(p *ProviderConfiguration) {
		p.Cache = cache.InMemValue
	}
}

// WithLRUCache applies least recently used caching (github.com/hashicorp/golang-lru).
// The provided size is the limit of the number of cached values. Once the limit is reached each new entry replaces the
// least recently used entry.
func WithLRUCache(size int) ProviderOption {
	return func(p *ProviderConfiguration) {
		if size > 0 {
			p.MaxCacheSize = size
		}
		p.Cache = cache.LRUValue
	}
}

// WithEventStreamConnectionMaxAttempts sets the maximum number of attempts to connect to flagd's event stream.
// On successful connection the attempts are reset.
func WithEventStreamConnectionMaxAttempts(i int) ProviderOption {
	return func(p *ProviderConfiguration) {
		p.EventStreamConnectionMaxAttempts = i
	}
}

// WithLogger sets the logger used by the provider.
func WithLogger(l logr.Logger) ProviderOption {
	return func(p *ProviderConfiguration) {
		p.log = l
	}
}

// WithTLS enables TLS. If certPath is not given, system certs are used.
func WithTLS(certPath string) ProviderOption {
	return func(p *ProviderConfiguration) {
		p.Tls = true
		p.CertPath = certPath
	}
}

// WithOtelInterceptor enable/disable otel interceptor for flagd communication
func WithOtelInterceptor(intercept bool) ProviderOption {
	return func(p *ProviderConfiguration) {
		p.OtelIntercept = intercept
	}
}

// WithRPCResolver sets flag resolver to RPC. RPC is the default resolving mechanism
func WithRPCResolver() ProviderOption {
	return func(p *ProviderConfiguration) {
		p.Resolver = rpc
	}
}

// WithInProcessResolver sets flag resolver to InProcess
func WithInProcessResolver() ProviderOption {
	return func(p *ProviderConfiguration) {
		p.Resolver = inProcess
	}
}

// WithOfflineFilePath file path to obtain flags used for provider in file mode.
func WithOfflineFilePath(path string) ProviderOption {
	return func(p *ProviderConfiguration) {
		p.OfflineFlagSourcePath = path
	}
}

// WithOfflinePollMs sets the interval (in ms) for polling the offline flag source file. Defaults to 5000ms.
func WithOfflinePollMs(offlinePollMs int) ProviderOption {
	return func(p *ProviderConfiguration) {
		p.OfflinePollMs = offlinePollMs
	}
}

// WithFileResolver sets flag resolver to File
func WithFileResolver() ProviderOption {
	return func(p *ProviderConfiguration) {
		p.Resolver = file
	}
}

// WithSelector sets the selector to be used for InProcess flag sync calls
func WithSelector(selector string) ProviderOption {
	return func(p *ProviderConfiguration) {
		p.Selector = selector
	}
}

// WithProviderID sets the providerID to be used for InProcess flag sync calls
func WithProviderID(providerID string) ProviderOption {
	return func(p *ProviderConfiguration) {
		p.ProviderId = providerID
	}
}

// FromEnv sets the provider configuration from environment variables (if set)
func FromEnv() ProviderOption {
	return func(p *ProviderConfiguration) {
		p.updateFromEnvVar()
	}
}

// WithCustomSyncProvider provides a custom implementation of the sync.ISync interface used by the inProcess Service
// This is only useful with inProcess resolver type
func WithCustomSyncProvider(customSyncProvider sync.ISync) ProviderOption {
	return WithCustomSyncProviderAndUri(customSyncProvider, defaultCustomSyncProviderUri)
}

// WithCustomSyncProviderAndUri provides a custom implementation of the sync.ISync interface used by the inProcess Service
// This is only useful with inProcess resolver type
func WithCustomSyncProviderAndUri(customSyncProvider sync.ISync, customSyncProviderUri string) ProviderOption {
	return func(p *ProviderConfiguration) {
		p.CustomSyncProvider = customSyncProvider
		p.CustomSyncProviderUri = customSyncProviderUri
	}
}

// WithEvaluator sets the evaluator to use for flag evaluations. Defaults to the flagd/core JSON evaluator.
// Only applicable in the in-process mode (in-process and file resolvers); the RPC resolver ignores it.
//
// Any type with the methods of flagdapi.Evaluator (module github.com/open-feature/go-sdk-contrib/tools/flagd-api)
// can be used; since its signatures use only builtin types, implementations need not import that module.
//
// Experimental: this option may change or be removed in future versions.
func WithEvaluator(evaluator flagdapi.Evaluator) ProviderOption {
	return func(p *ProviderConfiguration) {
		p.Evaluator = evaluator
	}
}

// WithGrpcDialOptionsOverride provides a set of custom grps.DialOption that will fully override the gRPC dial options used by
// the InProcess resolver with gRPC syncer. All the other provider options that also set dial options (e.g. WithTLS, or WithCertificatePath)
// will be silently ignored.
// This is only useful with inProcess resolver type
func WithGrpcDialOptionsOverride(grpcDialOptionsOverride []grpc.DialOption) ProviderOption {
	return func(p *ProviderConfiguration) {
		p.GrpcDialOptionsOverride = grpcDialOptionsOverride
	}
}

// WithContextEnricher allows adding a custom context enricher for the in-process provider.
func WithContextEnricher(contextEnricher ContextEnricher) ProviderOption {
	return func(p *ProviderConfiguration) {
		p.ContextEnricher = contextEnricher
	}
}

// WithRetryGracePeriod allows to set a time window for the transition from stale to error state
func WithRetryGracePeriod(gracePeriod int) ProviderOption {
	return func(p *ProviderConfiguration) {
		p.RetryGracePeriod = gracePeriod
	}
}

// WithRetryBackoffMs sets the initial backoff duration (in milliseconds) for retrying failed connections
func WithRetryBackoffMs(retryBackoffMs int) ProviderOption {
	return func(p *ProviderConfiguration) {
		p.RetryBackoffMs = retryBackoffMs
	}
}

// WithRetryBackoffMaxMs sets the maximum backoff duration (in milliseconds) for retrying failed connections
func WithRetryBackoffMaxMs(retryBackoffMaxMs int) ProviderOption {
	return func(p *ProviderConfiguration) {
		p.RetryBackoffMaxMs = retryBackoffMaxMs
	}
}

// WithFatalStatusCodes allows to set a list of gRPC status codes, which will cause streams to give up
// and put the provider in a PROVIDER_FATAL state
func WithFatalStatusCodes(fatalStatusCodes []string) ProviderOption {
	return func(p *ProviderConfiguration) {
		p.FatalStatusCodes = fatalStatusCodes
	}
}

// WithDeadline sets the deadline for unary (one-way) RPCs, as well as the initialization deadline.
// If initialization does not complete within this time, Init will return an error. Defaults to 500ms.
func WithDeadline(deadlineMs int) ProviderOption {
	return func(p *ProviderConfiguration) {
		p.DeadlineMs = deadlineMs
	}
}

// WithStreamDeadline sets the deadline (in ms) for streaming calls in the rpc and in-process resolvers.
// It acts as an application-layer keepalive: once the deadline elapses the stream is recycled (a fresh
// stream is opened) rather than being left open indefinitely. Set to 0 to disable. Defaults to 600000ms.
func WithStreamDeadline(streamDeadlineMs int) ProviderOption {
	return func(p *ProviderConfiguration) {
		p.StreamDeadlineMs = streamDeadlineMs
	}
}

// WithKeepAliveTime sets the HTTP/2 keepalive time (in ms) for the rpc and in-process resolvers. When
// greater than 0, a keepalive ping is sent on the connection after it has been idle for this duration.
// Set to 0 to disable. Defaults to 0.
func WithKeepAliveTime(keepAliveMs int64) ProviderOption {
	return func(p *ProviderConfiguration) {
		p.KeepAliveTime = keepAliveMs
	}
}
