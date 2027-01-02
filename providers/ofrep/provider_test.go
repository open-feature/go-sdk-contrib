package ofrep

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/open-feature/go-sdk/openfeature"

	"github.com/open-feature/go-sdk-contrib/providers/ofrep/internal/outbound"
)

func TestConfigurations(t *testing.T) {
	t.Run("validate header provider", func(t *testing.T) {
		c := outbound.Configuration{}

		WithHeaderProvider(func() (key string, value string) {
			return "HEADER", "VALUE"
		})(&c)

		h, v := c.Callbacks[0]()

		if h != "HEADER" {
			t.Errorf("expected header %s, but got %s", "HEADER", h)
		}

		if v != "VALUE" {
			t.Errorf("expected value %s, but got %s", "VALUE", v)
		}
	})

	t.Run("validate bearer token", func(t *testing.T) {
		c := outbound.Configuration{}

		WithBearerToken("TOKEN")(&c)

		h, v := c.Callbacks[0]()

		if h != "Authorization" {
			t.Errorf("expected header %s, but got %s", "Authorization", h)
		}

		if v != "Bearer TOKEN" {
			t.Errorf("expected value %s, but got %s", "Bearer TOKEN", v)
		}
	})

	t.Run("validate api auth key", func(t *testing.T) {
		c := outbound.Configuration{}

		WithApiKeyAuth("TOKEN")(&c)

		h, v := c.Callbacks[0]()

		if h != "X-API-Key" {
			t.Errorf("expected header %s, but got %s", "X-API-Key", h)
		}

		if v != "TOKEN" {
			t.Errorf("expected value %s, but got %s", "TOKEN", v)
		}
	})

	t.Run("validate custom header", func(t *testing.T) {
		c := outbound.Configuration{}

		WithHeader("X-Custom-Header", "CustomValue")(&c)

		h, v := c.Callbacks[0]()

		if h != "X-Custom-Header" {
			t.Errorf("expected header %s, but got %s", "X-Custom-Header", h)
		}

		if v != "CustomValue" {
			t.Errorf("expected value %s, but got %s", "CustomValue", v)
		}
	})

	t.Run("validate base URI override", func(t *testing.T) {
		c := outbound.Configuration{BaseURI: "http://initial.example.com"}

		WithBaseURI("http://override.example.com")(&c)

		if c.BaseURI != "http://override.example.com" {
			t.Errorf("expected BaseURI %s, but got %s", "http://override.example.com", c.BaseURI)
		}
	})

	t.Run("validate timeout configuration", func(t *testing.T) {
		c := outbound.Configuration{}

		WithTimeout(5 * time.Second)(&c)

		if c.Timeout != 5*time.Second {
			t.Errorf("expected Timeout %v, but got %v", 5*time.Second, c.Timeout)
		}
	})
}

func TestWiringE2E(t *testing.T) {
	// mock server with mocked response
	server := httptest.NewServer(
		mockHandler{
			response: "{\"value\":true,\"key\":\"my-flag\",\"reason\":\"STATIC\",\"variant\":\"true\",\"metadata\":{}}",
			t:        t,
		},
	)
	t.Cleanup(server.Close)

	// custom client with reduced timeout
	customClient := &http.Client{
		Timeout: 1 * time.Second,
	}

	provider := NewProvider(server.URL, WithClient(customClient))
	booleanEvaluation := provider.BooleanEvaluation(context.Background(), "flag", false, nil)

	if booleanEvaluation.Value != true {
		t.Errorf("expected %v, but got %v", true, booleanEvaluation.Value)
	}

	if booleanEvaluation.Variant != "true" {
		t.Errorf("expected %v, but got %v", "true", booleanEvaluation.Variant)
	}

	if booleanEvaluation.Reason != openfeature.StaticReason {
		t.Errorf("expected %v, but got %v", openfeature.StaticReason, booleanEvaluation.Reason)
	}

	if booleanEvaluation.Error() != nil {
		t.Errorf("expected no errors, but got %v", booleanEvaluation.Error())
	}
}

type mockHandler struct {
	response string
	t        *testing.T
}

func (r mockHandler) ServeHTTP(resp http.ResponseWriter, req *http.Request) {
	resp.WriteHeader(http.StatusOK)
	_, err := resp.Write([]byte(r.response))
	if err != nil {
		r.t.Logf("error wriging bytes: %v", err)
	}
}

func TestWithFromEnv(t *testing.T) {
	tests := []struct {
		name            string
		envVars         map[string]string
		initialConfig   outbound.Configuration
		baseURI         string
		wantBaseURI     string
		wantTimeout     time.Duration
		wantHeaders     map[string]string
		unwantedHeaders []string
	}{
		{
			name: "configure endpoint from env",
			envVars: map[string]string{
				"OFREP_ENDPOINT": "http://test.example.com",
			},
			initialConfig: outbound.Configuration{},
			wantBaseURI:   "http://test.example.com",
		},
		{
			name: "configure timeout from env with raw milliseconds",
			envVars: map[string]string{
				"OFREP_TIMEOUT_MS": "3000",
			},
			initialConfig: outbound.Configuration{},
			wantTimeout:   3 * time.Second,
		},
		{
			name: "configure timeout from env with negative milliseconds",
			envVars: map[string]string{
				"OFREP_TIMEOUT_MS": "-5000",
			},
			initialConfig: outbound.Configuration{Timeout: 33 * time.Second},
			wantTimeout:   33 * time.Second,
		},
		{
			name: "ignore invalid timeout",
			envVars: map[string]string{
				"OFREP_TIMEOUT_MS": "invalid",
			},
			initialConfig: outbound.Configuration{Timeout: 10 * time.Second},
			wantTimeout:   10 * time.Second,
		},
		{
			name: "overflowing timeout is ignored",
			envVars: map[string]string{
				// math.MaxInt64 / time.Millisecond + 1
				"OFREP_TIMEOUT_MS": "9223372036855",
			},
			initialConfig: outbound.Configuration{Timeout: 10 * time.Second},
			wantTimeout:   10 * time.Second,
		},
		{
			name: "configure custom headers from env",
			envVars: map[string]string{
				"OFREP_HEADERS": "X-Custom-1=Value1,X-Custom-2=Value2",
			},
			initialConfig: outbound.Configuration{},
			wantHeaders: map[string]string{
				"X-Custom-1": "Value1",
				"X-Custom-2": "Value2",
			},
		},
		{
			name: "configure all options from env",
			envVars: map[string]string{
				"OFREP_ENDPOINT":   "http://all.example.com",
				"OFREP_TIMEOUT_MS": "3000",
				"OFREP_HEADERS":    "X-Test=TestValue",
			},
			initialConfig: outbound.Configuration{},
			wantBaseURI:   "http://all.example.com",
			wantTimeout:   3 * time.Second,
			wantHeaders: map[string]string{
				"X-Test": "TestValue",
			},
		},
		{
			name: "empty env variables do not override defaults",
			envVars: map[string]string{
				"OFREP_ENDPOINT":   "",
				"OFREP_TIMEOUT_MS": "",
			},
			initialConfig: outbound.Configuration{
				BaseURI: "http://default.example.com",
				Timeout: 15 * time.Second,
			},
			wantBaseURI: "http://default.example.com",
			wantTimeout: 15 * time.Second,
		},
		{
			name: "configure headers with baggage header format",
			envVars: map[string]string{
				"OFREP_HEADERS": "Key1=value1 ,Key2=val%3Due2,Key3=base64==,Key4 = 50%25",
			},
			initialConfig: outbound.Configuration{},
			wantHeaders: map[string]string{
				"Key1": "value1",
				"Key2": "val=ue2",
				"Key3": "base64==",
				"Key4": "50%",
			},
		},
		{
			name: "configure headers with auth header format",
			envVars: map[string]string{
				"OFREP_HEADERS": "Authorization=Bearer%20token,X-Custom=value",
			},
			initialConfig: outbound.Configuration{},
			wantHeaders: map[string]string{
				"Authorization": "Bearer token",
				"X-Custom":      "value",
			},
		},
		{
			name: "skip malformed headers and keep valid ones",
			envVars: map[string]string{
				"OFREP_HEADERS": "X-Good=ok,Bad Name=value,X-Inject=line%0Abreak,X-Nul=bad%00value,=no-name,MalformedPair",
			},
			initialConfig: outbound.Configuration{},
			wantHeaders: map[string]string{
				"X-Good": "ok",
			},
			unwantedHeaders: []string{"", "Bad Name", "X-Inject", "X-Nul"},
		},
		{
			name: "programmatic baseURI overrides env",
			envVars: map[string]string{
				"OFREP_ENDPOINT": "http://env.example.com",
			},
			initialConfig: outbound.Configuration{},
			baseURI:       "http://programmatic.example.com",
			wantBaseURI:   "http://programmatic.example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// isolate the test from OFREP environment variables of the host
			t.Setenv("OFREP_ENDPOINT", "")
			t.Setenv("OFREP_TIMEOUT_MS", "")
			t.Setenv("OFREP_HEADERS", "")
			for key, value := range tt.envVars {
				t.Setenv(key, value)
			}

			c := tt.initialConfig
			WithFromEnv()(&c)
			if tt.baseURI != "" {
				c.BaseURI = tt.baseURI
			}

			if tt.wantBaseURI != "" && c.BaseURI != tt.wantBaseURI {
				t.Errorf("expected BaseURI %s, but got %s", tt.wantBaseURI, c.BaseURI)
			}

			if tt.wantTimeout != 0 && c.Timeout != tt.wantTimeout {
				t.Errorf("expected Timeout %v, but got %v", tt.wantTimeout, c.Timeout)
			}

			actualHeaders := make(map[string]string)
			for _, cb := range c.Callbacks {
				k, v := cb()
				actualHeaders[k] = v
			}

			if tt.wantHeaders != nil {
				for expectedKey, expectedValue := range tt.wantHeaders {
					if actualValue, ok := actualHeaders[expectedKey]; !ok {
						t.Errorf("expected header %s not found", expectedKey)
					} else if actualValue != expectedValue {
						t.Errorf("expected %s=%s, but got %s=%s", expectedKey, expectedValue, expectedKey, actualValue)
					}
				}
			}

			if len(tt.wantHeaders) == 0 && len(actualHeaders) != 0 {
				t.Errorf("expected no headers, but got %v", actualHeaders)
			}

			for _, header := range tt.unwantedHeaders {
				if value, ok := actualHeaders[header]; ok {
					t.Errorf("expected header %s to be skipped, but got %s", header, value)
				}
			}
		})
	}
}

func TestOptionOrdering(t *testing.T) {
	tests := []struct {
		name        string
		baseURI     string
		envVars     map[string]string
		options     []Option
		wantBaseURI string
		wantTimeout time.Duration
		wantHeaders map[string]string
	}{
		{
			name:        "constructor base URI overrides env by default",
			baseURI:     "https://base.example.com",
			envVars:     map[string]string{"OFREP_ENDPOINT": "https://env.example.com"},
			wantBaseURI: "https://base.example.com",
		},
		{
			name:        "WithFromEnv after constructor base URI overrides it",
			baseURI:     "https://base.example.com",
			envVars:     map[string]string{"OFREP_ENDPOINT": "https://env.example.com"},
			options:     []Option{WithFromEnv()},
			wantBaseURI: "https://env.example.com",
		},
		{
			name:        "programmatic base URI overrides env by default",
			envVars:     map[string]string{"OFREP_ENDPOINT": "https://env.example.com"},
			options:     []Option{WithBaseURI("https://programmatic.example.com")},
			wantBaseURI: "https://programmatic.example.com",
		},
		{
			name:    "WithFromEnv after base URI overrides programmatic",
			envVars: map[string]string{"OFREP_ENDPOINT": "https://env.example.com"},
			options: []Option{
				WithBaseURI("https://programmatic.example.com"),
				WithFromEnv(),
			},
			wantBaseURI: "https://env.example.com",
		},
		{
			name:    "WithFromEnv before base URI is overridden programmatically",
			envVars: map[string]string{"OFREP_ENDPOINT": "https://env.example.com"},
			options: []Option{
				WithFromEnv(),
				WithBaseURI("https://programmatic.example.com"),
			},
			wantBaseURI: "https://programmatic.example.com",
		},
		{
			name:        "programmatic timeout overrides env by default",
			envVars:     map[string]string{"OFREP_TIMEOUT_MS": "5000"},
			options:     []Option{WithTimeout(30 * time.Second)},
			wantTimeout: 30 * time.Second,
		},
		{
			name:    "WithFromEnv after timeout overrides programmatic",
			envVars: map[string]string{"OFREP_TIMEOUT_MS": "5000"},
			options: []Option{
				WithTimeout(30 * time.Second),
				WithFromEnv(),
			},
			wantTimeout: 5 * time.Second,
		},
		{
			name:    "WithFromEnv before timeout is overridden programmatically",
			envVars: map[string]string{"OFREP_TIMEOUT_MS": "5000"},
			options: []Option{
				WithFromEnv(),
				WithTimeout(30 * time.Second),
			},
			wantTimeout: 30 * time.Second,
		},
		{
			name:        "programmatic header overrides env by default",
			envVars:     map[string]string{"OFREP_HEADERS": "X-Test=env"},
			options:     []Option{WithHeader("X-Test", "programmatic")},
			wantHeaders: map[string]string{"X-Test": "programmatic"},
		},
		{
			name:    "WithFromEnv after header overrides programmatic",
			envVars: map[string]string{"OFREP_HEADERS": "X-Test=env"},
			options: []Option{
				WithHeader("X-Test", "programmatic"),
				WithFromEnv(),
			},
			wantHeaders: map[string]string{"X-Test": "env"},
		},
		{
			name:    "WithFromEnv before header is overridden programmatically",
			envVars: map[string]string{"OFREP_HEADERS": "X-Test=env"},
			options: []Option{
				WithFromEnv(),
				WithHeader("X-Test", "programmatic"),
			},
			wantHeaders: map[string]string{"X-Test": "programmatic"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// isolate the test from OFREP environment variables of the host
			t.Setenv("OFREP_ENDPOINT", "")
			t.Setenv("OFREP_TIMEOUT_MS", "")
			t.Setenv("OFREP_HEADERS", "")
			for key, value := range tt.envVars {
				t.Setenv(key, value)
			}

			cfg := newConfiguration(tt.baseURI, tt.options...)

			if tt.wantBaseURI != "" && cfg.BaseURI != tt.wantBaseURI {
				t.Errorf("expected BaseURI %s, but got %s", tt.wantBaseURI, cfg.BaseURI)
			}

			if tt.wantTimeout != 0 && cfg.Timeout != tt.wantTimeout {
				t.Errorf("expected Timeout %v, but got %v", tt.wantTimeout, cfg.Timeout)
			}

			// Headers are applied in callback order, so later callbacks win.
			actualHeaders := make(map[string]string)
			for _, cb := range cfg.Callbacks {
				k, v := cb()
				actualHeaders[k] = v
			}

			if tt.wantHeaders != nil {
				if len(actualHeaders) != len(tt.wantHeaders) {
					t.Errorf("expected %d headers, but got %d: %v", len(tt.wantHeaders), len(actualHeaders), actualHeaders)
				}
				for expectedKey, expectedValue := range tt.wantHeaders {
					if actualValue, ok := actualHeaders[expectedKey]; !ok {
						t.Errorf("expected header %s not found", expectedKey)
					} else if actualValue != expectedValue {
						t.Errorf("expected %s=%s, but got %s=%s", expectedKey, expectedValue, expectedKey, actualValue)
					}
				}
			}
		})
	}
}
