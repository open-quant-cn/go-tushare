package tushare

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"resty.dev/v3"
)

func TestNewClient(t *testing.T) {
	client, err := NewClient(ClientConfig{Token: "token"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	if client.Transport == nil {
		t.Fatal("expected Resty client to be initialized")
	}

	if got := client.Transport.BaseURL(); got != DeafaultEndpoint {
		t.Fatalf("expected base URL %q, got %q", DeafaultEndpoint, got)
	}

	if got := len(client.Transport.RetryConditions()); got != 1 {
		t.Fatalf("expected 1 retry condition by default, got %d", got)
	}

	if got := client.Transport.RetryCount(); got != DefaultRetryCount {
		t.Fatalf("expected retry count %d by default, got %d", DefaultRetryCount, got)
	}

	if got := client.Transport.Header().Get("Authorization"); got != "" {
		t.Fatalf("expected no authorization header, got %q", got)
	}
}

func TestNewClientMissingToken(t *testing.T) {
	if _, err := NewClient(ClientConfig{}); !errors.Is(err, ErrMissingToken) {
		t.Fatalf("expected ErrMissingToken, got %v", err)
	}
}

func TestNewClientWithHTTPURL(t *testing.T) {
	const endpoint = "https://example.com"

	client, err := NewClient(ClientConfig{Token: "token"}, WithHTTPURL(endpoint))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	if got := client.Transport.BaseURL(); got != endpoint {
		t.Fatalf("expected base URL %q, got %q", endpoint, got)
	}
}

func TestNewClientOptions(t *testing.T) {
	const endpoint = "https://option.example.com"

	client, err := NewClient(
		ClientConfig{Token: "config-token", Endpoint: "https://config.example.com"},
		WithToken("option-token"),
		WithHTTPURL(endpoint),
		WithRetryConfig(RetryConfig{ConstantDelay: &RetryConstantDelayStrategy{Count: 2, WaitTime: 1}}),
		WithCircuitBreakerConfig(CircuitBreakerConfig{
			Enabled: true,
			Count:   &CircuitBreakerCount{FailureThreshold: 2, SuccessThreshold: 1, ResetTimeout: 5},
		}),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	if got := client.Config.Token; got != "option-token" {
		t.Fatalf("expected token %q, got %q", "option-token", got)
	}

	if got := client.Transport.BaseURL(); got != endpoint {
		t.Fatalf("expected base URL %q, got %q", endpoint, got)
	}

	if got := client.Transport.RetryCount(); got != 2 {
		t.Fatalf("expected retry count 2, got %d", got)
	}

	if !client.Config.CircuitBreaker.Enabled {
		t.Fatal("expected the circuit breaker configuration to be applied")
	}
}

func TestNewClientRetryConstantDelay(t *testing.T) {
	client, err := NewClient(ClientConfig{
		Token: "token",
		Retry: RetryConfig{
			ConstantDelay: &RetryConstantDelayStrategy{Count: 2, WaitTime: 1},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	if got := client.Transport.RetryCount(); got != 2 {
		t.Fatalf("expected retry count 2, got %d", got)
	}

	if client.Transport.RetryDelayStrategy() == nil {
		t.Fatal("expected a constant delay strategy")
	}

	if !client.Transport.IsRetryAllowNonIdempotent() {
		t.Fatal("expected retries to be allowed for POST requests")
	}

	if got := len(client.Transport.RetryConditions()); got != 1 {
		t.Fatalf("expected 1 retry condition, got %d", got)
	}
}

func TestNewClientRetryDefaults(t *testing.T) {
	client, err := NewClient(ClientConfig{
		Token: "token",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	if client.Config.Retry.ExponentialBackoff == nil {
		t.Fatal("expected the default exponential backoff strategy")
	}

	if got := client.Transport.RetryCount(); got != DefaultRetryCount {
		t.Fatalf("expected retry count %d, got %d", DefaultRetryCount, got)
	}

	if got := client.Transport.RetryWaitTime(); got != DefaultRetryWaitTimeMin*time.Second {
		t.Fatalf("expected minimum wait time %s, got %s", DefaultRetryWaitTimeMin*time.Second, got)
	}

	if got := client.Transport.RetryMaxWaitTime(); got != DefaultRetryWaitTimeMax*time.Second {
		t.Fatalf("expected maximum wait time %s, got %s", DefaultRetryWaitTimeMax*time.Second, got)
	}

	if client.Transport.RetryDelayStrategy() != nil {
		t.Fatal("expected the resty backoff strategy to be kept")
	}
}

func TestNewClientRetryExponentialBackoff(t *testing.T) {
	client, err := NewClient(ClientConfig{
		Token: "token",
		Retry: RetryConfig{
			ExponentialBackoff: &ExponentialBackoffStrategy{Count: 3, WaitTimeMin: 1, WaitTimeMax: 5},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	if got := client.Transport.RetryCount(); got != 3 {
		t.Fatalf("expected retry count 3, got %d", got)
	}

	if got := client.Transport.RetryWaitTime(); got != time.Second {
		t.Fatalf("expected minimum wait time %s, got %s", time.Second, got)
	}

	if got := client.Transport.RetryMaxWaitTime(); got != 5*time.Second {
		t.Fatalf("expected maximum wait time %s, got %s", 5*time.Second, got)
	}

	if client.Transport.RetryDelayStrategy() != nil {
		t.Fatal("expected the resty backoff strategy to be kept")
	}
}

func TestNewClientRetryBothStrategies(t *testing.T) {
	client, err := NewClient(ClientConfig{
		Token: "token",
		Retry: RetryConfig{
			ConstantDelay:      &RetryConstantDelayStrategy{Count: 2, WaitTime: 1},
			ExponentialBackoff: &ExponentialBackoffStrategy{Count: 5, WaitTimeMin: 1, WaitTimeMax: 5},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	if got := client.Transport.RetryCount(); got != 5 {
		t.Fatalf("expected the exponential backoff count 5, got %d", got)
	}

	if got := client.Transport.RetryMaxWaitTime(); got != 5*time.Second {
		t.Fatalf("expected maximum wait time %s, got %s", 5*time.Second, got)
	}

	if client.Transport.RetryDelayStrategy() != nil {
		t.Fatal("expected the resty backoff strategy to be kept")
	}
}

func TestNewClientRetryDisabled(t *testing.T) {
	client, err := NewClient(ClientConfig{
		Token: "token",
		Retry: RetryConfig{Disabled: true},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	if got := len(client.Transport.RetryConditions()); got != 0 {
		t.Fatalf("expected no retry conditions when retry is disabled, got %d", got)
	}

	if client.Config.Retry.ExponentialBackoff != nil {
		t.Fatal("expected no retry defaults when retry is disabled")
	}

	if got := client.Transport.RetryCount(); got != 0 {
		t.Fatalf("expected no retries when retry is disabled, got %d", got)
	}
}

func TestNewClientInvalidRetryConfig(t *testing.T) {
	tests := []struct {
		name  string
		retry RetryConfig
	}{
		{
			name: "constant delay without count",
			retry: RetryConfig{
				ConstantDelay: &RetryConstantDelayStrategy{WaitTime: 1},
			},
		},
		{
			name: "exponential backoff without count",
			retry: RetryConfig{
				ExponentialBackoff: &ExponentialBackoffStrategy{WaitTimeMin: 1, WaitTimeMax: 2},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewClient(ClientConfig{Token: "token", Retry: tt.retry}); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestNewClientInvalidCircuitBreakerConfig(t *testing.T) {
	tests := []struct {
		name string
		cb   CircuitBreakerConfig
	}{
		{
			name: "no mode",
			cb:   CircuitBreakerConfig{Enabled: true},
		},
		{
			name: "both modes",
			cb: CircuitBreakerConfig{
				Enabled: true,
				Count:   &CircuitBreakerCount{FailureThreshold: 1, SuccessThreshold: 1, ResetTimeout: 1},
				Ratio:   &CircuitBreakerRatio{FailureRatio: 0.5, MinRequests: 1, ResetTimeout: 1},
			},
		},
		{
			name: "count without failure threshold",
			cb: CircuitBreakerConfig{
				Enabled: true,
				Count:   &CircuitBreakerCount{SuccessThreshold: 1, ResetTimeout: 1},
			},
		},
		{
			name: "count without reset timeout",
			cb: CircuitBreakerConfig{
				Enabled: true,
				Count:   &CircuitBreakerCount{FailureThreshold: 1, SuccessThreshold: 1},
			},
		},
		{
			name: "ratio out of range",
			cb: CircuitBreakerConfig{
				Enabled: true,
				Ratio:   &CircuitBreakerRatio{FailureRatio: 1.5, MinRequests: 1, ResetTimeout: 1},
			},
		},
		{
			name: "ratio without reset timeout",
			cb: CircuitBreakerConfig{
				Enabled: true,
				Ratio:   &CircuitBreakerRatio{FailureRatio: 0.5, MinRequests: 1},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewClient(ClientConfig{Token: "token", CircuitBreaker: tt.cb}); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestNewClientCircuitBreakerCount(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)

	client, err := NewClient(ClientConfig{
		Token:    "token",
		Endpoint: server.URL,
		Retry:    RetryConfig{Disabled: true},
		CircuitBreaker: CircuitBreakerConfig{
			Enabled: true,
			Count:   &CircuitBreakerCount{FailureThreshold: 1, SuccessThreshold: 1, ResetTimeout: 1},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	if _, err := client.Transport.R().Post("/"); err != nil {
		t.Fatalf("unexpected error on the first request: %v", err)
	}

	if _, err := client.Transport.R().Post("/"); !errors.Is(err, resty.ErrCircuitBreakerOpen) {
		t.Fatalf("expected the circuit breaker to be open, got %v", err)
	}
}

func TestNewClientCircuitBreakerRatio(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)

	client, err := NewClient(ClientConfig{
		Token:    "token",
		Endpoint: server.URL,
		Retry:    RetryConfig{Disabled: true},
		CircuitBreaker: CircuitBreakerConfig{
			Enabled: true,
			Ratio:   &CircuitBreakerRatio{FailureRatio: 1, MinRequests: 1, ResetTimeout: 1},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	if _, err := client.Transport.R().Post("/"); err != nil {
		t.Fatalf("unexpected error on the first request: %v", err)
	}

	if _, err := client.Transport.R().Post("/"); !errors.Is(err, resty.ErrCircuitBreakerOpen) {
		t.Fatalf("expected the circuit breaker to be open, got %v", err)
	}
}

func TestNewClientCircuitBreakerPolicies(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	client, err := NewClient(ClientConfig{
		Token:    "token",
		Endpoint: server.URL,
		Retry:    RetryConfig{Disabled: true},
		CircuitBreaker: CircuitBreakerConfig{
			Enabled: true,
			Count: &CircuitBreakerCount{
				FailureThreshold: 1,
				SuccessThreshold: 1,
				ResetTimeout:     1,
				Policies: []CircuitBreakerPolicy{
					func(resp *resty.Response) bool {
						return resp.StatusCode() == http.StatusOK
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	if _, err := client.Transport.R().Post("/"); err != nil {
		t.Fatalf("unexpected error on the first request: %v", err)
	}

	if _, err := client.Transport.R().Post("/"); !errors.Is(err, resty.ErrCircuitBreakerOpen) {
		t.Fatalf("expected the configured policy to open the circuit breaker, got %v", err)
	}
}

func newRetryTestResponse(t *testing.T, status int, body string) *resty.Response {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	client := resty.New()
	t.Cleanup(func() { _ = client.Close() })

	res, err := client.R().SetBody(map[string]string{"api_name": "stock_basic"}).Post(server.URL)
	if err != nil {
		t.Fatalf("unexpected request error: %v", err)
	}

	return res
}

func TestDefaultRetryConditionStatusTransportError(t *testing.T) {
	if !DefaultRetryConditionStatus(nil, errors.New("dial tcp: connection refused")) {
		t.Fatal("expected a transport error without response to be retried")
	}

	res := newRetryTestResponse(t, http.StatusOK, `{"code":0,"msg":"","data":null}`)
	if !DefaultRetryConditionStatus(res, errors.New("read: connection reset by peer")) {
		t.Fatal("expected a transport error with response to be retried")
	}
}

func TestDefaultRetryConditionStatusNilResponse(t *testing.T) {
	if DefaultRetryConditionStatus(nil, nil) {
		t.Fatal("expected no retry without response and without error")
	}
}

func TestDefaultRetryConditionStatusHTTPStatus(t *testing.T) {
	tests := []struct {
		status int
		want   bool
	}{
		{http.StatusOK, false},
		{http.StatusBadRequest, false},
		{http.StatusTooManyRequests, true},
		{http.StatusInternalServerError, true},
		{http.StatusBadGateway, true},
		{http.StatusNotImplemented, false},
	}

	for _, tt := range tests {
		res := newRetryTestResponse(t, tt.status, `{"code":0,"msg":"","data":null}`)
		if got := DefaultRetryConditionStatus(res, nil); got != tt.want {
			t.Errorf("status %d: expected retry %t, got %t", tt.status, tt.want, got)
		}
	}
}

func TestDefaultRetryConditionStatusBodyCode(t *testing.T) {
	tests := []struct {
		name string
		body string
		want bool
	}{
		{"rate limit exceeded", `{"code":40203,"msg":"rate limit exceeded","data":null}`, true},
		{"success", `{"code":0,"msg":null,"data":{"fields":[],"items":[],"has_more":false}}`, false},
		{"other business error", `{"code":40001,"msg":"bad token","data":null}`, false},
		{"non json body", `<html>bad gateway</html>`, false},
		{"empty body", ``, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := newRetryTestResponse(t, http.StatusOK, tt.body)
			if got := DefaultRetryConditionStatus(res, nil); got != tt.want {
				t.Errorf("expected retry %t, got %t", tt.want, got)
			}
		})
	}
}

func TestDefaultRetryConditionStatusKeepsBodyReadable(t *testing.T) {
	body := `{"code":40001,"msg":"bad token","data":null}`
	res := newRetryTestResponse(t, http.StatusOK, body)

	if DefaultRetryConditionStatus(res, nil) {
		t.Fatal("expected no retry for a non retryable business error")
	}

	if got := res.String(); got != body {
		t.Fatalf("expected body to stay readable, got %q", got)
	}
}

func TestDefaultRetryConditionStatusResponseWithoutRequest(t *testing.T) {
	res := &resty.Response{RawResponse: &http.Response{StatusCode: http.StatusOK}}

	if DefaultRetryConditionStatus(res, nil) {
		t.Fatal("expected no retry for a response without request")
	}
}

func TestNewClientRateLimitDefaults(t *testing.T) {
	client, err := NewClient(ClientConfig{Token: "token"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	if got := client.Config.RateLimit.RequestsPerMinute; got != DefaultRequestsPerMinute {
		t.Fatalf("expected %d requests per minute by default, got %d", DefaultRequestsPerMinute, got)
	}

	if client.Transport.RateLimiter() == nil {
		t.Fatal("expected a rate limiter on the transport")
	}
}

func TestNewClientWithRateLimitConfig(t *testing.T) {
	client, err := NewClient(
		ClientConfig{Token: "token", RateLimit: RateLimitConfig{RequestsPerMinute: 10}},
		WithRateLimitConfig(RateLimitConfig{RequestsPerMinute: 20}),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	if got := client.Config.RateLimit.RequestsPerMinute; got != 20 {
		t.Fatalf("expected 20 requests per minute, got %d", got)
	}
}

func TestResolveRateLimit(t *testing.T) {
	tests := []struct {
		name    string
		points  uint
		apiName string
		options RequestOption
		want    RateLimitConfig
	}{
		{
			name:    "base rate limit of the client",
			apiName: "unknown_api",
			want:    RateLimitConfig{RequestsPerMinute: 10},
		},
		{
			name:    "rate limit of the api",
			apiName: StockBasicAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 50},
		},
		{
			name:    "rate limit of the daily api",
			apiName: StockDailyBarAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 50},
		},
		{
			name:    "one point below the higher tier of the daily api",
			points:  4999,
			apiName: StockDailyBarAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 50},
		},
		{
			name:    "higher tier of the daily api",
			points:  5000,
			apiName: StockDailyBarAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 500},
		},
		{
			name:    "rate limit of the report_rc api",
			apiName: StockAnalystEarningsForecastAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 10, RequestsPerDay: 10},
		},
		{
			name:    "one point below the higher tier of the report_rc api",
			points:  7999,
			apiName: StockAnalystEarningsForecastAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 10, RequestsPerDay: 10},
		},
		{
			name:    "higher tier of the report_rc api",
			points:  8000,
			apiName: StockAnalystEarningsForecastAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 10, RequestsPerDay: 100000},
		},
		{
			name:    "highest tier of the report_rc api",
			points:  10000,
			apiName: StockAnalystEarningsForecastAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 10},
		},
		{
			name:    "points above the highest tier of the report_rc api",
			points:  100000,
			apiName: StockAnalystEarningsForecastAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 10},
		},
		{
			name:    "rate limit of the cyq_perf api",
			apiName: StockDailyChipStatisticsAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 10, RequestsPerDay: 20000},
		},
		{
			name:    "one point below the higher tier of the cyq_perf api",
			points:  9999,
			apiName: StockDailyChipStatisticsAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 10, RequestsPerDay: 20000},
		},
		{
			name:    "higher tier of the cyq_perf api",
			points:  10000,
			apiName: StockDailyChipStatisticsAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 10, RequestsPerDay: 200000},
		},
		{
			name:    "highest tier of the cyq_perf api",
			points:  15000,
			apiName: StockDailyChipStatisticsAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 10},
		},
		{
			name:    "rate limit of the stk_holdernumber api",
			apiName: StockShareholderCountAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 200},
		},
		{
			name:    "rate limit of the cyq_chips api",
			apiName: StockDailyChipDistributionAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 200, RequestsPerDay: 20000},
		},
		{
			name:    "higher tier of the cyq_chips api",
			points:  10000,
			apiName: StockDailyChipDistributionAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 200, RequestsPerDay: 200000},
		},
		{
			name:    "highest tier of the cyq_chips api",
			points:  15000,
			apiName: StockDailyChipDistributionAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 200},
		},
		{
			name:    "rate limit of the slb_len api",
			apiName: StockDailyMarginRefinancingSummaryAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 200},
		},
		{
			name:    "rate limit of the limit_list_d api",
			apiName: StockDailyPriceLimitListAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 200, RequestsPerDay: 10000},
		},
		{
			name:    "one point below the higher tier of the limit_list_d api",
			points:  7999,
			apiName: StockDailyPriceLimitListAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 200, RequestsPerDay: 10000},
		},
		{
			name:    "higher tier of the limit_list_d api",
			points:  8000,
			apiName: StockDailyPriceLimitListAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 500},
		},
		{
			name:    "rate limit of the kpl_list api",
			apiName: StockDailyPriceLimitListKPLAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 200, RequestsPerDay: 10000},
		},
		{
			name:    "higher tier of the kpl_list api",
			points:  8000,
			apiName: StockDailyPriceLimitListKPLAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 500},
		},
		{
			name:    "rate limit of the limit_list_ths api",
			apiName: StockDailyPriceLimitListTHSAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 500},
		},
		{
			name:    "rate limit of the limit_step api",
			apiName: StockDailyPriceLimitUpLadderAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 500},
		},
		{
			name:    "rate limit of the limit_cpt_list api",
			apiName: StockDailyPriceLimitUpSectorListAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 500},
		},
		{
			name:    "rate limit of the ths_member api",
			apiName: StockSectorMemberTHSAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 200},
		},
		{
			name:    "rate limit of the etf_basic api",
			apiName: FundETFBasicAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 10},
		},
		{
			name:    "higher tier of the etf_basic api",
			points:  8000,
			apiName: FundETFBasicAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 500},
		},
		{
			name:    "rate limit of the fund_portfolio api",
			apiName: FundHoldingAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 200},
		},
		{
			name:    "higher tier of the fund_portfolio api",
			points:  8000,
			apiName: FundHoldingAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 500},
		},
		{
			name:    "rate limit of the cb_factor_pro api",
			apiName: ConvertibleBondDailyTechnicalFactorsAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 500},
		},
		{
			name:    "rate limit of the fund_factor_pro api",
			apiName: FundProDailyTechFactorsAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 30},
		},
		{
			name:    "higher tier of the fund_factor_pro api",
			points:  8000,
			apiName: FundProDailyTechFactorsAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 500},
		},
		{
			name:    "rate limit of the idx_factor_pro api",
			apiName: IndexDailyTechnicalFactorsAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 30},
		},
		{
			name:    "higher tier of the idx_factor_pro api",
			points:  8000,
			apiName: IndexDailyTechnicalFactorsAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 500},
		},
		{
			name:    "rate limit of the idx_anns api",
			apiName: IndexProviderAnnouncementAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 50, RequestsPerDay: 1000},
		},
		{
			name:    "fixed rate limit of the idx_anns api",
			points:  100000,
			apiName: IndexProviderAnnouncementAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 50, RequestsPerDay: 1000},
		},
		{
			name:    "rate limit of the shibor_lpr api",
			apiName: CnlprAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 50},
		},
		{
			name:    "higher tier of the shibor_lpr api",
			points:  5000,
			apiName: CnlprAPIName,
			want:    RateLimitConfig{RequestsPerMinute: 500},
		},
		{
			name:    "options of the request",
			apiName: StockBasicAPIName,
			options: RequestOption{RateLimit: &RateLimitConfig{RequestsPerMinute: 5}},
			want:    RateLimitConfig{RequestsPerMinute: 5},
		},
		{
			name:    "options of the request without a limit of the api",
			apiName: "unknown_api",
			options: RequestOption{RateLimit: &RateLimitConfig{RequestsPerMinute: 5}},
			want:    RateLimitConfig{RequestsPerMinute: 5},
		},
		{
			name:    "options of the request disable the rate limit",
			apiName: StockBasicAPIName,
			options: RequestOption{RateLimit: &RateLimitConfig{}},
			want:    RateLimitConfig{},
		},
		{
			name:    "options of the request disable the daily limit",
			apiName: StockAnalystEarningsForecastAPIName,
			options: RequestOption{RateLimit: &RateLimitConfig{}},
			want:    RateLimitConfig{},
		},
		{
			name:    "options of the request keep the resolved minute limit",
			apiName: StockAnalystEarningsForecastAPIName,
			options: RequestOption{RateLimit: &RateLimitConfig{RequestsPerDay: 100000}},
			want:    RateLimitConfig{RequestsPerMinute: 10, RequestsPerDay: 100000},
		},
		{
			name:    "options of the request keep the resolved daily limit",
			apiName: StockDailyPriceLimitListAPIName,
			options: RequestOption{RateLimit: &RateLimitConfig{RequestsPerMinute: 5}},
			want:    RateLimitConfig{RequestsPerMinute: 5, RequestsPerDay: 10000},
		},
		{
			name:    "options of the request add a daily limit",
			apiName: "unknown_api",
			options: RequestOption{RateLimit: &RateLimitConfig{RequestsPerDay: 3}},
			want:    RateLimitConfig{RequestsPerMinute: 10, RequestsPerDay: 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(ClientConfig{
				Token:     "token",
				Points:    tt.points,
				RateLimit: RateLimitConfig{RequestsPerMinute: 10},
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			t.Cleanup(func() { _ = client.Transport.Close() })

			if got := client.resolveRateLimit(tt.apiName, tt.options); got != tt.want {
				t.Errorf("expected %+v, got %+v", tt.want, got)
			}
		})
	}
}

func TestAPIRateLimitTiersAreAscending(t *testing.T) {
	for apiName, tiers := range apiRateLimits {
		if len(tiers) == 0 {
			t.Errorf("%s: expected at least one tier", apiName)
			continue
		}

		for i, tier := range tiers[1:] {
			if tier.minPoints <= tiers[i].minPoints {
				t.Errorf("%s: tier %d requires %d points, tier %d requires %d points", apiName, i, tiers[i].minPoints, i+1, tier.minPoints)
			}
		}
	}
}

func TestResolveRateLimitDailyDefaults(t *testing.T) {
	client, err := NewClient(ClientConfig{Token: "token"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	want := map[string]uint{
		StockAnalystEarningsForecastAPIName: 10,
		StockDailyChipStatisticsAPIName:     20000,
		StockDailyChipDistributionAPIName:   20000,
		StockDailyPriceLimitListAPIName:     10000,
		StockDailyPriceLimitListKPLAPIName:  10000,
		IndexProviderAnnouncementAPIName:    1000,
		StockMinuteBarAPIName:               300000,
	}

	got := make(map[string]uint)
	for apiName := range apiRateLimits {
		if day := client.resolveRateLimit(apiName, RequestOption{}).RequestsPerDay; day > 0 {
			got[apiName] = day
		}
	}

	if !maps.Equal(got, want) {
		t.Fatalf("expected the daily limits %v, got %v", want, got)
	}
}

func TestAPIRateLimiterWithoutRateLimit(t *testing.T) {
	limiter := newAPIRateLimiter()

	if err := limiter.Allow(context.Background()); err != nil {
		t.Fatalf("expected no rate limit without a limit in the context, got %v", err)
	}
}

// fakeClock is the clock of a rate limiter under test.
type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.now
}

func (c *fakeClock) Set(now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.now = now
}

// dailyUsed returns the requests counted for an API today.
func dailyUsed(limiter *apiRateLimiter, apiName string) uint {
	limiter.mu.Lock()
	defer limiter.mu.Unlock()

	counter, ok := limiter.daily[apiName]
	if !ok {
		return 0
	}

	return counter.used
}

// dailyCounters returns the number of daily counters of a rate limiter.
func dailyCounters(limiter *apiRateLimiter) int {
	limiter.mu.Lock()
	defer limiter.mu.Unlock()

	return len(limiter.daily)
}

func TestAPIRateLimiterDailyQuota(t *testing.T) {
	limiter := newAPIRateLimiter()
	ctx := withRateLimit(context.Background(), StockAnalystEarningsForecastAPIName, RateLimitConfig{RequestsPerDay: 2})

	for i := 1; i <= 2; i++ {
		if err := limiter.Allow(ctx); err != nil {
			t.Fatalf("expected request %d to be allowed, got %v", i, err)
		}
	}

	err := limiter.Allow(ctx)
	if !errors.Is(err, ErrDailyLimitExceeded) {
		t.Fatalf("expected ErrDailyLimitExceeded, got %v", err)
	}
	if !errors.Is(err, resty.ErrRateLimitExceeded) {
		t.Fatalf("expected the error to wrap resty.ErrRateLimitExceeded, got %v", err)
	}

	if got := dailyUsed(limiter, StockAnalystEarningsForecastAPIName); got != 2 {
		t.Fatalf("expected 2 counted requests, got %d", got)
	}
}

func TestAPIRateLimiterDailyExhaustedSkipsMinuteWait(t *testing.T) {
	limiter := newAPIRateLimiter()
	ctx := withRateLimit(context.Background(), StockAnalystEarningsForecastAPIName, RateLimitConfig{RequestsPerMinute: 1, RequestsPerDay: 1})

	if err := limiter.Allow(ctx); err != nil {
		t.Fatalf("unexpected error on the first request: %v", err)
	}

	// The next minute token is a minute away, the exhausted daily quota has
	// to reject the request without waiting for it.
	waitCtx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()

	err := limiter.Allow(waitCtx)
	if !errors.Is(err, ErrDailyLimitExceeded) {
		t.Fatalf("expected ErrDailyLimitExceeded, got %v", err)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected the daily quota to be checked before the minute token, got %v", err)
	}
}

func TestAPIRateLimiterDailyExhaustionWakesQueuedRequests(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		limiter := newAPIRateLimiter()
		ctx := withRateLimit(context.Background(), StockAnalystEarningsForecastAPIName, RateLimitConfig{RequestsPerMinute: 1, RequestsPerDay: 2})
		ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
		defer cancel()

		if err := limiter.Allow(ctx); err != nil {
			t.Fatal(err)
		}

		// Four requests queue for the last daily slot behind the same minute bucket.
		start := time.Now()
		results := make(chan error, 4)
		for range cap(results) {
			go func() { results <- limiter.Allow(ctx) }()
		}
		synctest.Wait()

		var allowed, exhausted int
		for range cap(results) {
			err := <-results
			switch {
			case err == nil:
				allowed++
			case errors.Is(err, ErrDailyLimitExceeded):
				exhausted++
			default:
				t.Errorf("expected a daily limit error, got %v", err)
			}
		}
		if allowed != 1 || exhausted != 3 || time.Since(start) != time.Minute {
			t.Fatalf("expected one success and three daily errors at 1m, got %d and %d at %v", allowed, exhausted, time.Since(start))
		}
	})
}

func TestAPIRateLimiterDailyExhaustionOnlyWakesMatchingLimits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		limiter := newAPIRateLimiter()
		const api = StockAnalystEarningsForecastAPIName
		ctx := context.Background()
		low := withRateLimit(ctx, api, RateLimitConfig{RequestsPerMinute: 1, RequestsPerDay: 2})
		high := withRateLimit(ctx, api, RateLimitConfig{RequestsPerMinute: 1, RequestsPerDay: 3})
		if err := limiter.Allow(low); err != nil {
			t.Fatal(err)
		}

		start := time.Now()
		lowResult, highResult := make(chan error, 1), make(chan error, 1)
		go func() { lowResult <- limiter.Allow(low) }()
		go func() { highResult <- limiter.Allow(high) }()
		synctest.Wait()

		// A different minute bucket spends the second daily slot immediately.
		if err := limiter.Allow(withRateLimit(ctx, api, RateLimitConfig{RequestsPerMinute: 2, RequestsPerDay: 3})); err != nil {
			t.Fatal(err)
		}
		if err := <-lowResult; !errors.Is(err, ErrDailyLimitExceeded) || time.Since(start) != 0 {
			t.Errorf("expected immediate daily exhaustion, got %v at %v", err, time.Since(start))
		}
		if err := <-highResult; err != nil || time.Since(start) != time.Minute {
			t.Errorf("expected the higher limit to pass at 1m, got %v at %v", err, time.Since(start))
		}
	})
}

func TestAPIRateLimiterDailyWaitCancelledDoesNotCount(t *testing.T) {
	limiter := newAPIRateLimiter()
	ctx := withRateLimit(context.Background(), StockAnalystEarningsForecastAPIName, RateLimitConfig{RequestsPerMinute: 1, RequestsPerDay: 2})

	if err := limiter.Allow(ctx); err != nil {
		t.Fatalf("unexpected error on the first request: %v", err)
	}

	waitCtx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()

	err := limiter.Allow(waitCtx)
	if !errors.Is(err, resty.ErrRateLimitExceeded) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected a rate limit error, got %v", err)
	}
	if errors.Is(err, ErrDailyLimitExceeded) {
		t.Fatalf("expected the cancelled wait to report the minute limit, got %v", err)
	}

	if got := dailyUsed(limiter, StockAnalystEarningsForecastAPIName); got != 1 {
		t.Fatalf("expected the cancelled wait not to be counted, got %d requests", got)
	}
	if len(limiter.daily[StockAnalystEarningsForecastAPIName].waiters) != 0 {
		t.Fatal("expected the expired wait to be removed")
	}
}

func TestAPIRateLimiterDailyWaitCrossesMidnight(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		limiter := newAPIRateLimiter()
		clock := &fakeClock{now: time.Date(2026, time.January, 1, 15, 59, 59, 0, time.UTC)}
		limiter.now = clock.Now
		const api = StockAnalystEarningsForecastAPIName
		ctx := withRateLimit(context.Background(), api, RateLimitConfig{RequestsPerMinute: 1, RequestsPerDay: 2})
		if err := limiter.Allow(ctx); err != nil {
			t.Fatal(err)
		}

		result := make(chan error, 1)
		go func() { result <- limiter.Allow(ctx) }()
		synctest.Wait()
		clock.Set(clock.Now().Add(time.Minute))
		if err := <-result; err != nil {
			t.Fatal(err)
		}
		if got := dailyUsed(limiter, api); got != 1 {
			t.Fatalf("expected the queued request to be the first of the new day, got %d", got)
		}
	})
}

func TestAPIRateLimiterDailyResetsOnBeijingMidnight(t *testing.T) {
	limiter := newAPIRateLimiter()

	// 15:59:59 UTC is 23:59:59 in Beijing.
	clock := &fakeClock{now: time.Date(2026, time.January, 1, 15, 59, 59, 0, time.UTC)}
	limiter.now = clock.Now

	ctx := withRateLimit(context.Background(), StockAnalystEarningsForecastAPIName, RateLimitConfig{RequestsPerDay: 1})

	if err := limiter.Allow(ctx); err != nil {
		t.Fatalf("unexpected error on the first request: %v", err)
	}
	if err := limiter.Allow(ctx); !errors.Is(err, ErrDailyLimitExceeded) {
		t.Fatalf("expected ErrDailyLimitExceeded, got %v", err)
	}

	// 16:00:00 UTC is midnight in Beijing.
	clock.Set(time.Date(2026, time.January, 1, 16, 0, 0, 0, time.UTC))

	if err := limiter.Allow(ctx); err != nil {
		t.Fatalf("expected the daily quota to reset at midnight in Beijing, got %v", err)
	}
	if err := limiter.Allow(ctx); !errors.Is(err, ErrDailyLimitExceeded) {
		t.Fatalf("expected ErrDailyLimitExceeded on the new day, got %v", err)
	}
}

func TestAPIRateLimiterDailyIsolatesAPIs(t *testing.T) {
	limiter := newAPIRateLimiter()
	first := withRateLimit(context.Background(), StockAnalystEarningsForecastAPIName, RateLimitConfig{RequestsPerDay: 1})
	second := withRateLimit(context.Background(), StockDailyChipStatisticsAPIName, RateLimitConfig{RequestsPerDay: 1})

	if err := limiter.Allow(first); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := limiter.Allow(first); !errors.Is(err, ErrDailyLimitExceeded) {
		t.Fatalf("expected ErrDailyLimitExceeded, got %v", err)
	}

	if err := limiter.Allow(second); err != nil {
		t.Fatalf("expected the quota of another api to be untouched, got %v", err)
	}
	if err := limiter.Allow(second); !errors.Is(err, ErrDailyLimitExceeded) {
		t.Fatalf("expected ErrDailyLimitExceeded, got %v", err)
	}
}

func TestAPIRateLimiterDailySharesUsageAcrossLimits(t *testing.T) {
	limiter := newAPIRateLimiter()
	ctx := withRateLimit(context.Background(), StockAnalystEarningsForecastAPIName, RateLimitConfig{RequestsPerDay: 2})

	for range 2 {
		if err := limiter.Allow(ctx); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	higher := withRateLimit(context.Background(), StockAnalystEarningsForecastAPIName, RateLimitConfig{RequestsPerDay: 3})
	if err := limiter.Allow(higher); err != nil {
		t.Fatalf("expected one more request with a higher limit, got %v", err)
	}
	if err := limiter.Allow(higher); !errors.Is(err, ErrDailyLimitExceeded) {
		t.Fatalf("expected the requests already counted to be shared, got %v", err)
	}
}

func TestAPIRateLimiterWithoutDailyLimit(t *testing.T) {
	limiter := newAPIRateLimiter()
	ctx := withRateLimit(context.Background(), StockBasicAPIName, RateLimitConfig{RequestsPerMinute: 6000})

	for range 3 {
		if err := limiter.Allow(ctx); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	if got := dailyCounters(limiter); got != 0 {
		t.Fatalf("expected no daily counter, got %d", got)
	}
}

func TestAPIRateLimiterDailyConcurrent(t *testing.T) {
	limiter := newAPIRateLimiter()
	ctx := withRateLimit(context.Background(), StockAnalystEarningsForecastAPIName, RateLimitConfig{RequestsPerDay: 10})

	var allowed atomic.Int32
	var wg sync.WaitGroup

	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := limiter.Allow(ctx); err == nil {
				allowed.Add(1)
			}
		}()
	}
	wg.Wait()

	if got := allowed.Load(); got != 10 {
		t.Fatalf("expected exactly 10 allowed requests, got %d", got)
	}
}

func newQueryTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client, err := NewClient(ClientConfig{
		Token:    "token",
		Endpoint: server.URL,
		Retry:    RetryConfig{Disabled: true},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	return client
}

func TestQueryPagination(t *testing.T) {
	var mu sync.Mutex
	var params []map[string]any

	client := newQueryTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Params map[string]any `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		mu.Lock()
		params = append(params, body.Params)
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		if offset, ok := body.Params["offset"].(float64); ok && offset > 0 {
			_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["000003.SZ"]],"has_more":false}}`))
			return
		}
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["000001.SZ"],["000002.SZ"]],"has_more":true}}`))
	})

	res, err := client.query(context.Background(), Request{
		APIName:  StockBasicAPIName,
		Paginate: true,
		PageSize: 2,
	}, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(res.Data.Items) != 3 {
		t.Fatalf("expected the items of both pages, got %d items", len(res.Data.Items))
	}
	if got := res.Data.Fields; len(got) != 1 || got[0] != "ts_code" {
		t.Fatalf("expected the fields of the first page, got %v", got)
	}
	if res.Data.HasMore {
		t.Fatal("expected has_more of the last page")
	}

	if len(params) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(params))
	}
	if got := params[0]["limit"]; got != float64(2) {
		t.Errorf("expected limit 2 on the first page, got %v", got)
	}
	if _, ok := params[0]["offset"]; ok {
		t.Errorf("expected no offset on the first page, got %v", params[0]["offset"])
	}
	if got := params[1]["offset"]; got != float64(2) {
		t.Errorf("expected offset 2 on the second page, got %v", got)
	}
	if got := params[1]["limit"]; got != float64(2) {
		t.Errorf("expected limit 2 on the second page, got %v", got)
	}
}

func TestQueryPaginationStopsOnEmptyPage(t *testing.T) {
	var calls atomic.Int32

	client := newQueryTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[],"has_more":true}}`))
	})

	res, err := client.query(context.Background(), Request{
		APIName:  StockBasicAPIName,
		Paginate: true,
	}, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}
	if len(res.Data.Items) != 0 {
		t.Fatalf("expected no items, got %d", len(res.Data.Items))
	}
}

func TestQueryPaginationStopsOnShortPage(t *testing.T) {
	var calls atomic.Int32

	client := newQueryTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["000001.SZ"],["000002.SZ"]],"has_more":true}}`))
	})

	res, err := client.query(context.Background(), Request{
		APIName:  StockBasicAPIName,
		Paginate: true,
		PageSize: 5,
	}, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}
	if len(res.Data.Items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(res.Data.Items))
	}
}

func TestQueryPaginationMaxPages(t *testing.T) {
	var calls atomic.Int32

	client := newQueryTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["000001.SZ"]],"has_more":true}}`))
	})

	res, err := client.query(context.Background(), Request{
		APIName:  StockBasicAPIName,
		Paginate: true,
		PageSize: 1,
	}, &RequestOption{RateLimit: &RateLimitConfig{}, MaxPages: 2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}
	if len(res.Data.Items) != 2 {
		t.Fatalf("expected the items of the 2 fetched pages, got %d items", len(res.Data.Items))
	}
	if !res.Data.HasMore {
		t.Fatal("expected has_more of the last page to report the rows that were not fetched")
	}
}

func TestQueryWithoutPagination(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	client := newQueryTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)

		var body struct {
			Params map[string]any `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		params = body.Params

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["000001.SZ"]],"has_more":true}}`))
	})

	res, err := client.query(context.Background(), Request{
		APIName: StockBasicAPIName,
		Params:  map[string]any{"exchange": "SZSE"},
	}, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}
	if len(res.Data.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(res.Data.Items))
	}
	if got := params["exchange"]; got != "SZSE" {
		t.Errorf("expected the params of the request, got %v", params)
	}
	if _, ok := params["limit"]; ok {
		t.Errorf("expected no limit parameter, got %v", params["limit"])
	}
	if _, ok := params["offset"]; ok {
		t.Errorf("expected no offset parameter, got %v", params["offset"])
	}
}

func newDailyLimitTestClient(t *testing.T, config ClientConfig, handler http.HandlerFunc) *Client {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	config.Token = "token"
	config.Endpoint = server.URL

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	return client
}

func TestQueryPaginationStopsOnDailyLimit(t *testing.T) {
	var calls atomic.Int32

	client := newDailyLimitTestClient(t, ClientConfig{
		Retry:     RetryConfig{Disabled: true},
		RateLimit: RateLimitConfig{RequestsPerMinute: 6000},
	}, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["000001.SZ"]],"has_more":true}}`))
	})

	res, err := client.query(context.Background(), Request{
		APIName:  StockAnalystEarningsForecastAPIName,
		Paginate: true,
		PageSize: 1,
	}, &RequestOption{RateLimit: &RateLimitConfig{RequestsPerDay: 2}})
	if !errors.Is(err, ErrDailyLimitExceeded) {
		t.Fatalf("expected ErrDailyLimitExceeded, got %v", err)
	}
	if res != nil {
		t.Fatalf("expected no partial result, got %+v", res)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected the third page not to reach the server, got %d requests", got)
	}
}

func TestQueryRetryStopsOnDailyLimit(t *testing.T) {
	var calls atomic.Int32

	client := newDailyLimitTestClient(t, ClientConfig{
		Retry:     RetryConfig{ConstantDelay: &RetryConstantDelayStrategy{Count: 1}},
		RateLimit: RateLimitConfig{RequestsPerMinute: 6000},
	}, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	})

	_, err := client.query(
		context.Background(),
		Request{APIName: StockAnalystEarningsForecastAPIName},
		&RequestOption{RateLimit: &RateLimitConfig{RequestsPerDay: 1}},
	)
	if !errors.Is(err, ErrDailyLimitExceeded) {
		t.Fatalf("expected ErrDailyLimitExceeded, got %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected the retry to be rejected locally, got %d requests", got)
	}
}

func TestWithPoints(t *testing.T) {
	client, err := NewClient(
		ClientConfig{Token: "token", Retry: RetryConfig{Disabled: true}},
		WithPoints(5000),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	if got := client.Config.Points; got != 5000 {
		t.Fatalf("expected 5000 points, got %d", got)
	}
}

func TestAPIErrorError(t *testing.T) {
	err := &APIError{Code: 40001, Msg: "bad token"}

	want := "tushare api error: code=40001, msg=bad token"
	if got := err.Error(); got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestAPIRateLimiterAllowContextDone(t *testing.T) {
	limiter := newAPIRateLimiter()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := limiter.Allow(withRateLimit(ctx, StockBasicAPIName, RateLimitConfig{RequestsPerMinute: 60}))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected a canceled context error, got %v", err)
	}
	if !errors.Is(err, resty.ErrRateLimitExceeded) {
		t.Fatalf("expected the error to wrap resty.ErrRateLimitExceeded, got %v", err)
	}
}

func TestAPIRateLimiterConsumeDailyContextDone(t *testing.T) {
	limiter := newAPIRateLimiter()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := limiter.consumeDaily(ctx, StockBasicAPIName, 10)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected a canceled context error, got %v", err)
	}
	if !errors.Is(err, resty.ErrRateLimitExceeded) {
		t.Fatalf("expected the error to wrap resty.ErrRateLimitExceeded, got %v", err)
	}

	if got := dailyUsed(limiter, StockBasicAPIName); got != 0 {
		t.Fatalf("expected no counted request, got %d", got)
	}
}

func TestResponseDecodeMarshalError(t *testing.T) {
	res := &Response{Data: &ResponseData{
		Fields: []string{"ts_code"},
		Items:  [][]any{{make(chan int)}},
	}}

	var items []map[string]any
	err := res.Decode(&items)

	var typeErr *json.UnsupportedTypeError
	if !errors.As(err, &typeErr) {
		t.Fatalf("expected a *json.UnsupportedTypeError, got %v", err)
	}
}
