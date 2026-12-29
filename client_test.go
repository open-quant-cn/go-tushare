package tushare

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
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
	client, err := NewClient(ClientConfig{Token: "token", RateLimit: RateLimitConfig{RequestsPerMinute: 10}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	tests := []struct {
		name    string
		apiName string
		options RequestOption
		want    uint
	}{
		{
			name:    "base rate limit of the client",
			apiName: "unknown_api",
			want:    10,
		},
		{
			name:    "rate limit of the api",
			apiName: stockBasicAPIName,
			want:    50,
		},
		{
			name:    "rate limit of the daily api",
			apiName: stockDailyBarAPIName,
			want:    50,
		},
		{
			name:    "rate limit of the stk_holdernumber api",
			apiName: stockShareholderCountAPIName,
			want:    200,
		},
		{
			name:    "rate limit of the cyq_chips api",
			apiName: stockDailyChipDistributionAPIName,
			want:    200,
		},
		{
			name:    "rate limit of the slb_len api",
			apiName: stockDailyMarginRefinancingSummaryAPIName,
			want:    200,
		},
		{
			name:    "rate limit of the limit_list_d api",
			apiName: stockDailyPriceLimitListAPIName,
			want:    200,
		},
		{
			name:    "rate limit of the kpl_list api",
			apiName: stockDailyPriceLimitListKPLAPIName,
			want:    200,
		},
		{
			name:    "rate limit of the limit_list_ths api",
			apiName: stockDailyPriceLimitListTHSAPIName,
			want:    500,
		},
		{
			name:    "rate limit of the limit_step api",
			apiName: stockDailyPriceLimitUpLadderAPIName,
			want:    500,
		},
		{
			name:    "rate limit of the limit_cpt_list api",
			apiName: stockDailyPriceLimitUpSectorListAPIName,
			want:    500,
		},
		{
			name:    "rate limit of the ths_member api",
			apiName: stockSectorMemberTHSAPIName,
			want:    200,
		},
		{
			name:    "rate limit of the fund_portfolio api",
			apiName: fundHoldingAPIName,
			want:    200,
		},
		{
			name:    "rate limit of the cb_factor_pro api",
			apiName: convertibleBondDailyTechnicalFactorsAPIName,
			want:    500,
		},
		{
			name:    "rate limit of the fund_factor_pro api",
			apiName: fundProDailyTechFactorsAPIName,
			want:    30,
		},
		{
			name:    "rate limit of the idx_factor_pro api",
			apiName: indexDailyTechnicalFactorsAPIName,
			want:    30,
		},
		{
			name:    "rate limit of the idx_anns api",
			apiName: indexProviderAnnouncementAPIName,
			want:    50,
		},
		{
			name:    "rate limit of the shibor_lpr api",
			apiName: cnlprAPIName,
			want:    50,
		},
		{
			name:    "options of the request",
			apiName: stockBasicAPIName,
			options: RequestOption{RateLimit: &RateLimitConfig{RequestsPerMinute: 5}},
			want:    5,
		},
		{
			name:    "options of the request without a limit of the api",
			apiName: "unknown_api",
			options: RequestOption{RateLimit: &RateLimitConfig{RequestsPerMinute: 5}},
			want:    5,
		},
		{
			name:    "options of the request disable the rate limit",
			apiName: stockBasicAPIName,
			options: RequestOption{RateLimit: &RateLimitConfig{}},
			want:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := client.resolveRateLimit(tt.apiName, tt.options).RequestsPerMinute; got != tt.want {
				t.Errorf("expected %d requests per minute, got %d", tt.want, got)
			}
		})
	}
}

func TestAPIRateLimiterWithoutRateLimit(t *testing.T) {
	limiter := newAPIRateLimiter()

	if err := limiter.Allow(context.Background()); err != nil {
		t.Fatalf("expected no rate limit without a limit in the context, got %v", err)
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
		APIName:  stockBasicAPIName,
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
		APIName:  stockBasicAPIName,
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
		APIName:  stockBasicAPIName,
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
		APIName:  stockBasicAPIName,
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
		APIName: stockBasicAPIName,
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
