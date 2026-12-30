package tushare

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"resty.dev/v3"
)

// Client is the main client for interacting with the Tushare API.
type Client struct {
	Transport *resty.Client
	Config    ClientConfig

	rateLimiter *apiRateLimiter
}

// NewClient creates a new Tushare API client with the provided configuration and options.
func NewClient(config ClientConfig, opts ...ClientOption) (*Client, error) {
	c := &Client{
		Config:    config,
		Transport: resty.New(),
	}
	for _, opt := range opts {
		opt(c)
	}
	if err := c.init(); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *Client) init() error {
	c.applyDefaults()

	if err := c.Config.Validate(); err != nil {
		return err
	}

	c.setupTransport()
	c.setupRetry()
	c.setupCircuitBreaker()
	c.setupRateLimit()

	return nil
}

// applyDefaults fills the configuration values that are not set.
func (c *Client) applyDefaults() {
	if c.Config.Endpoint == "" {
		c.Config.Endpoint = DeafaultEndpoint
	}
	if !c.Config.Retry.Disabled && c.Config.Retry.ConstantDelay == nil && c.Config.Retry.ExponentialBackoff == nil {
		c.Config.Retry.ExponentialBackoff = &ExponentialBackoffStrategy{
			Count:       DefaultRetryCount,
			WaitTimeMin: DefaultRetryWaitTimeMin,
			WaitTimeMax: DefaultRetryWaitTimeMax,
		}
	}
	if c.Config.RateLimit.RequestsPerMinute == 0 {
		c.Config.RateLimit.RequestsPerMinute = DefaultRequestsPerMinute
	}
}

// setupTransport configures the HTTP client. The token is sent in the request
// body, so no auth header is set here.
func (c *Client) setupTransport() {
	c.Transport.SetHeader("Content-Type", "application/json")
	c.Transport.SetHeader("Accept", "application/json")
	c.Transport.SetBaseURL(c.Config.Endpoint)
}

// setupRetry configures the retry of the client. The exponential backoff wins
// when both strategies are configured.
func (c *Client) setupRetry() {
	if c.Config.Retry.Disabled {
		return
	}

	switch {
	case c.Config.Retry.ExponentialBackoff != nil:
		backoff := c.Config.Retry.ExponentialBackoff
		c.Transport.SetRetryCount(int(backoff.Count))
		c.Transport.SetRetryWaitTime(time.Duration(backoff.WaitTimeMin) * time.Second)
		c.Transport.SetRetryMaxWaitTime(time.Duration(backoff.WaitTimeMax) * time.Second)
	case c.Config.Retry.ConstantDelay != nil:
		delay := c.Config.Retry.ConstantDelay
		c.Transport.SetRetryCount(int(delay.Count))
		c.Transport.SetRetryDelayStrategy(resty.RetryConstantDelayStrategy(time.Duration(delay.WaitTime) * time.Second))
	}

	// Tushare queries are sent as POST requests, which resty does not retry
	// by default.
	c.Transport.SetRetryAllowNonIdempotent(true)
	c.Transport.AddRetryConditions(DefaultRetryConditionStatus)
}

// setupCircuitBreaker configures the circuit breaker of the client. resty has
// no request level circuit breaker, so it applies to every request.
func (c *Client) setupCircuitBreaker() {
	if !c.Config.CircuitBreaker.Enabled {
		return
	}

	switch {
	case c.Config.CircuitBreaker.Count != nil:
		count := c.Config.CircuitBreaker.Count
		c.Transport.SetCircuitBreaker(resty.NewCircuitBreakerCount(
			uint64(count.FailureThreshold),
			uint64(count.SuccessThreshold),
			time.Duration(count.ResetTimeout)*time.Second,
			circuitBreakerPolicies(count.Policies)...,
		))
	case c.Config.CircuitBreaker.Ratio != nil:
		ratio := c.Config.CircuitBreaker.Ratio
		c.Transport.SetCircuitBreaker(resty.NewCircuitBreakerRatio(
			ratio.FailureRatio,
			ratio.MinRequests,
			time.Duration(ratio.ResetTimeout)*time.Second,
			circuitBreakerPolicies(ratio.Policies)...,
		))
	}
}

// setupRateLimit configures the rate limiter of the client, the limit of each
// request is resolved in newRequest.
func (c *Client) setupRateLimit() {
	c.rateLimiter = newAPIRateLimiter()
	c.Transport.SetRateLimiter(c.rateLimiter)
}

// query posts a request to the Tushare API and returns the decoded response.
// A non-zero code in the response is returned as an *APIError.
//
// The options of the request override the rate limit of the request and the
// retry configuration of the client.
//
// A request that enables pagination is sent page by page until the API
// reports no more rows, the items of the pages are merged into a single
// response. Every page goes through the rate limit and the retry of the
// request. The MaxPages option of the request stops the pagination earlier,
// the response then keeps the has_more of the last page.
func (c *Client) query(ctx context.Context, request Request, opts ...*RequestOption) (*Response, error) {
	options, err := mergeRequestOption(opts)
	if err != nil {
		return nil, fmt.Errorf("tushare: request %s: %w", request.APIName, err)
	}

	var result *Response
	offset := request.Offset

	for pages := uint(1); ; pages++ {
		page := request
		page.Offset = offset

		res, err := c.queryPage(ctx, page, options)
		if err != nil {
			return nil, err
		}

		switch {
		case result == nil:
			result = res
		case result.Data != nil && res.Data != nil:
			result.Data.Items = append(result.Data.Items, res.Data.Items...)
			result.Data.HasMore = res.Data.HasMore
		}

		if !request.Paginate || !hasMoreRows(res, request) {
			return result, nil
		}
		if options.MaxPages > 0 && pages >= options.MaxPages {
			return result, nil
		}

		offset += uint(len(res.Data.Items))
	}
}

// queryPage posts a single page of a request to the Tushare API and returns
// the decoded response. A non-zero code in the response is returned as an
// *APIError.
func (c *Client) queryPage(ctx context.Context, request Request, options RequestOption) (*Response, error) {
	req := c.newRequest(ctx, request, options)

	res, err := req.Post("/")
	if err != nil {
		return nil, fmt.Errorf("tushare: request %s: %w", request.APIName, err)
	}

	var result Response
	if err := json.Unmarshal(res.Bytes(), &result); err != nil {
		return nil, fmt.Errorf("tushare: decode %s response (status %d): %w", request.APIName, res.StatusCode(), err)
	}

	if result.Code != 0 {
		return nil, &APIError{Code: result.Code, Msg: result.Msg}
	}

	return &result, nil
}

// newRequest builds the resty request of a single page with the rate limit
// and the retry of the request.
func (c *Client) newRequest(ctx context.Context, request Request, options RequestOption) *resty.Request {
	params := request.Params
	if params == nil {
		params = &page{}
	}
	if paged, ok := params.(pagedParams); ok {
		paged.setPage(request.PageSize, request.Offset)
	}

	req := c.Transport.R().
		SetContext(c.applyRequestRateLimit(ctx, request, options)).
		SetBody(requestBody{
			APIName: request.APIName,
			Token:   c.Config.Token,
			Params:  params,
			Fields:  request.Fields,
		})

	c.applyRequestRetry(req, options.Retry)

	return req
}

// requestBody is the body of a Tushare request.
type requestBody struct {
	APIName string `json:"api_name"`
	Token   string `json:"token"`
	Params  any    `json:"params"`
	Fields  string `json:"fields,omitempty"`
}

// page carries the pagination parameters of a page. The params of a paginated
// API embed it, so the limit and the offset of a page travel with the other
// parameters and their json tags, omitempty included, decide what is sent.
type page struct {
	Limit  uint `json:"limit,omitempty"`
	Offset uint `json:"offset,omitempty"`
}

// setPage sets the pagination parameters of the page.
func (p *page) setPage(limit, offset uint) {
	p.Limit = limit
	p.Offset = offset
}

// pagedParams is implemented by the params of a paginated API, the client
// sets the pagination parameters of every page it fetches.
type pagedParams interface {
	setPage(limit, offset uint)
}

// hasMoreRows reports whether another page of the request has to be fetched:
// the API reports more rows and the page is neither empty nor shorter than
// the requested page size.
func hasMoreRows(res *Response, request Request) bool {
	if res.Data == nil || !res.Data.HasMore {
		return false
	}
	if len(res.Data.Items) == 0 {
		return false
	}
	if request.PageSize > 0 && uint(len(res.Data.Items)) < request.PageSize {
		return false
	}

	return true
}

// applyRequestRateLimit returns the context that makes the rate limiter of
// the client apply the rate limit of the request. resty has no request level
// rate limiter, so the limit travels in the context of the request.
func (c *Client) applyRequestRateLimit(ctx context.Context, request Request, options RequestOption) context.Context {
	rateLimit := c.resolveRateLimit(request.APIName, options)
	if rateLimit.RequestsPerMinute == 0 && rateLimit.RequestsPerDay == 0 {
		return ctx
	}

	return withRateLimit(ctx, request.APIName, rateLimit)
}

// resolveRateLimit returns the rate limit that applies to a request: the
// options of the request first, then the tier of the API the points of the
// client reach, then the base rate limit of the client.
func (c *Client) resolveRateLimit(apiName string, options RequestOption) RateLimitConfig {
	resolved := c.resolveAPIRateLimit(apiName)

	if options.RateLimit != nil {
		// An empty configuration turns both limits off, a positive value
		// overrides a single limit and a zero value keeps the resolved one.
		if *options.RateLimit == (RateLimitConfig{}) {
			return RateLimitConfig{}
		}
		if options.RateLimit.RequestsPerMinute > 0 {
			resolved.RequestsPerMinute = options.RateLimit.RequestsPerMinute
		}
		if options.RateLimit.RequestsPerDay > 0 {
			resolved.RequestsPerDay = options.RateLimit.RequestsPerDay
		}
	}

	return resolved
}

// resolveAPIRateLimit returns the rate limit of the tier the points of the
// client reach: the first tier of the API, raised to every higher tier the
// points reach. An API that declares no tier uses the base rate limit of the
// client, and so does a tier that declares no requests per minute. A tier
// that declares no requests per day has no daily limit, the client
// configuration never provides one.
func (c *Client) resolveAPIRateLimit(apiName string) RateLimitConfig {
	limit := RateLimitConfig{RequestsPerMinute: c.Config.RateLimit.RequestsPerMinute}

	if tiers, ok := apiRateLimits[apiName]; ok && len(tiers) > 0 {
		limit = tiers[0].limit
		for _, tier := range tiers[1:] {
			if c.Config.Points < tier.minPoints {
				break
			}
			limit = tier.limit
		}
	}

	if limit.RequestsPerMinute == 0 {
		limit.RequestsPerMinute = c.Config.RateLimit.RequestsPerMinute
	}

	return limit
}

// applyRequestRetry overrides the retry configuration of the client for a
// single request, it does nothing when the options do not set a retry. The
// exponential backoff wins when both strategies are set.
func (c *Client) applyRequestRetry(req *resty.Request, retry RetryConfig) {
	if !retry.isSet() {
		return
	}

	if retry.Disabled {
		req.SetRetryCount(0)
		return
	}

	switch {
	case retry.ExponentialBackoff != nil:
		backoff := retry.ExponentialBackoff
		req.SetRetryCount(int(backoff.Count))
		req.SetRetryWaitTime(time.Duration(backoff.WaitTimeMin) * time.Second)
		req.SetRetryMaxWaitTime(time.Duration(backoff.WaitTimeMax) * time.Second)
		// Drop the delay strategy of the client, resty falls back to its
		// exponential backoff.
		req.SetRetryDelayStrategy(nil)
	case retry.ConstantDelay != nil:
		delay := retry.ConstantDelay
		req.SetRetryCount(int(delay.Count))
		req.SetRetryDelayStrategy(resty.RetryConstantDelayStrategy(time.Duration(delay.WaitTime) * time.Second))
	default:
		return
	}

	// Tushare queries are sent as POST requests, which resty does not retry
	// by default, and a client with retry disabled registers no retry
	// condition for the request to inherit.
	req.SetRetryAllowNonIdempotent(true)
	if len(c.Transport.RetryConditions()) == 0 {
		req.AddRetryConditions(DefaultRetryConditionStatus)
	}
}

// ClientOption defines a function type for configuring the Tushare API client.
type ClientOption func(*Client)

// WithToken sets the API token for the Tushare API client.
// It allows users to override the token provided in the client configuration.
func WithToken(token string) ClientOption {
	return func(c *Client) {
		c.Config.Token = token
	}
}

// WithHTTPURL sets the HTTP URL for the Tushare API client.
// It allows users to specify a custom endpoint for API requests.
func WithHTTPURL(url string) ClientOption {
	return func(c *Client) {
		c.Config.Endpoint = url
	}
}

// WithRetryConfig sets the retry configuration for the Tushare API client.
// It allows users to customize how failed requests are retried.
func WithRetryConfig(retryConfig RetryConfig) ClientOption {
	return func(c *Client) {
		c.Config.Retry = retryConfig
	}
}

// WithCircuitBreakerConfig sets the circuit breaker configuration for the Tushare API client.
// It allows users to customize the behavior of the circuit breaker for handling failures.
func WithCircuitBreakerConfig(cbConfig CircuitBreakerConfig) ClientOption {
	return func(c *Client) {
		c.Config.CircuitBreaker = cbConfig
	}
}

// WithRateLimitConfig sets the base rate limit configuration for the Tushare API client.
// It applies to every API that does not declare its own limit, only its
// requests per minute are used: an API that declares no requests per day has
// no daily limit.
func WithRateLimitConfig(rateLimitConfig RateLimitConfig) ClientOption {
	return func(c *Client) {
		c.Config.RateLimit = rateLimitConfig
	}
}

// WithPoints sets the points of the account for the Tushare API client. Every
// API selects the rate limit tier its points reach, the first tier is used
// when no points are set.
func WithPoints(points uint) ClientOption {
	return func(c *Client) {
		c.Config.Points = points
	}
}

const (
	// DeafaultEndpoint is the default endpoint for the Tushare API.
	DeafaultEndpoint = "https://api.tushare.pro"
	// DefaultRetryCount is the default number of retry attempts after a failed request.
	DefaultRetryCount = 3
	// DefaultRetryWaitTimeMin is the default minimum wait time (in seconds) before the first retry attempt.
	DefaultRetryWaitTimeMin = 1
	// DefaultRetryWaitTimeMax is the default maximum wait time (in seconds) between retry attempts.
	DefaultRetryWaitTimeMax = 30
	// CodeRateLimitExceeded is the error code returned by the Tushare API when the rate limit is exceeded.
	CodeRateLimitExceeded = 40203
	// DefaultRequestsPerMinute is the default number of requests allowed per
	// minute by the client.
	DefaultRequestsPerMinute = 50
)

var (
	// ErrMissingToken is returned when the client configuration does not include a token.
	ErrMissingToken = errors.New("missing token in client configuration")
	// ErrDailyLimitExceeded is returned when the requests an API allows per
	// day are used up. It wraps resty.ErrRateLimitExceeded, so errors.Is
	// tells the daily quota apart from the rate limit per minute.
	ErrDailyLimitExceeded = fmt.Errorf("tushare: daily limit exceeded: %w", resty.ErrRateLimitExceeded)
)

// -------------------------------------------------------------------------------------
// ClientConfig
// -------------------------------------------------------------------------------------

// ClientConfig holds the configuration for the Tushare API client.
type ClientConfig struct {
	// Token is the authentication token for accessing the Tushare API.
	Token string `json:"token"`
	// Endpoint is the base URL for the Tushare API. If not set, it defaults to DeafaultEndpoint.
	Endpoint string `json:"endpoint"`
	// Points is the number of points of the account, it selects the rate limit
	// tier of every API. A zero value selects the first tier of every API.
	Points uint `json:"points,omitempty"`

	// CircuitBreaker holds the configuration for the circuit breaker functionality.
	CircuitBreaker CircuitBreakerConfig `json:"circuit_breaker,omitempty"`
	// Retry holds the configuration for retrying failed requests.
	Retry RetryConfig `json:"retry,omitempty"`
	// RateLimit holds the base rate limit of the client, used by every API
	// that does not declare its own limit. If not set, it defaults to
	// DefaultRequestsPerMinute.
	RateLimit RateLimitConfig `json:"rate_limit,omitempty"`
}

// Validate checks the ClientConfig for required fields and returns an error if any are missing or invalid.
func (cfg *ClientConfig) Validate() error {
	if cfg.Token == "" {
		return ErrMissingToken
	}

	if err := cfg.Retry.validate(); err != nil {
		return err
	}

	return cfg.CircuitBreaker.validate()
}

// -------------------------------------------------------------------------------------
// CircuitBreakerConfig
// -------------------------------------------------------------------------------------

// CircuitBreakerConfig holds the configuration for the circuit breaker functionality.
type CircuitBreakerConfig struct {
	Enabled bool                 `json:"enabled,omitempty"`
	Count   *CircuitBreakerCount `json:"count,omitempty"`
	Ratio   *CircuitBreakerRatio `json:"ratio,omitempty"`
}

// validate checks that an enabled circuit breaker selects exactly one mode with
// values resty can work with.
func (cfg *CircuitBreakerConfig) validate() error {
	if !cfg.Enabled {
		return nil
	}

	switch {
	case cfg.Count != nil && cfg.Ratio != nil:
		return errors.New("circuit breaker: count and ratio are mutually exclusive")
	case cfg.Count != nil:
		return cfg.Count.validate()
	case cfg.Ratio != nil:
		return cfg.Ratio.validate()
	default:
		return errors.New("circuit breaker: count or ratio is required when circuit breaker is enabled")
	}
}

func (cfg *CircuitBreakerCount) validate() error {
	if cfg.FailureThreshold == 0 {
		return errors.New("circuit breaker: count.failure_threshold must be greater than 0")
	}
	if cfg.ResetTimeout == 0 {
		return errors.New("circuit breaker: count.reset_timeout must be greater than 0")
	}

	return nil
}

func (cfg *CircuitBreakerRatio) validate() error {
	if !(cfg.FailureRatio > 0 && cfg.FailureRatio <= 1) {
		return errors.New("circuit breaker: ratio.failure_ratio must be greater than 0 and at most 1")
	}
	if cfg.ResetTimeout == 0 {
		return errors.New("circuit breaker: ratio.reset_timeout must be greater than 0")
	}

	return nil
}

// CircuitBreakerCount holds the configuration for a count-based circuit breaker.
type CircuitBreakerCount struct {
	// FailureThreshold is the number of consecutive failures before the circuit breaker trips.
	FailureThreshold uint `json:"failure_threshold,omitempty"`
	// SuccessThreshold is the number of consecutive successes required to close the circuit breaker after it has tripped.
	SuccessThreshold uint `json:"success_threshold,omitempty"`
	// ResetTimeout is the duration (in seconds) to wait before attempting to reset the circuit breaker after it has tripped.
	ResetTimeout uint `json:"reset_timeout,omitempty"`

	// Policies is a list of custom circuit breaker policies that can be applied to the client.
	Policies []CircuitBreakerPolicy `json:"-"`
}

// CircuitBreakerRatio holds the configuration for a ratio-based circuit breaker.
type CircuitBreakerRatio struct {
	// FailureRatio is the ratio of failed requests to total requests that triggers the circuit breaker.
	FailureRatio float64 `json:"failure_ratio,omitempty"`
	// SuccessRatio is the ratio of successful requests to total requests required to close the circuit breaker after it has tripped.
	MinRequests uint64 `json:"min_requests,omitempty"`
	// ResetTimeout is the duration (in seconds) to wait before attempting to reset the circuit breaker after it has tripped.
	ResetTimeout uint `json:"reset_timeout,omitempty"`

	// Policies is a list of custom circuit breaker policies that can be applied to the client.
	Policies []CircuitBreakerPolicy `json:"-"`
}

// CircuitBreakerPolicy defines a function type for custom circuit breaker policies.
type CircuitBreakerPolicy func(resp *resty.Response) bool

// -------------------------------------------------------------------------------------
// RetryConfig
// -------------------------------------------------------------------------------------

// RetryConfig holds the configuration for retrying failed requests.
type RetryConfig struct {
	// Disabled indicates whether retry functionality is disabled. Retry is
	// enabled by default.
	Disabled bool `json:"disabled,omitempty"`
	// ConstantDelay defines the configuration for a constant delay retry strategy.
	ConstantDelay *RetryConstantDelayStrategy `json:"constant_delay,omitempty"`
	// ExponentialBackoff defines the configuration for an exponential delay retry strategy.
	ExponentialBackoff *ExponentialBackoffStrategy `json:"exponential_backoff,omitempty"`
}

// isSet reports whether the configuration overrides the retry behavior of
// the client.
func (cfg *RetryConfig) isSet() bool {
	return cfg.Disabled || cfg.ConstantDelay != nil || cfg.ExponentialBackoff != nil
}

// validate checks that the retry strategy that will be used actually retries.
// When both strategies are configured, the exponential backoff is used.
func (cfg *RetryConfig) validate() error {
	if cfg.Disabled {
		return nil
	}

	switch {
	case cfg.ExponentialBackoff != nil:
		if cfg.ExponentialBackoff.Count == 0 {
			return errors.New("retry: exponential_backoff.count must be greater than 0")
		}
	case cfg.ConstantDelay != nil:
		if cfg.ConstantDelay.Count == 0 {
			return errors.New("retry: constant_delay.count must be greater than 0")
		}
	}

	return nil
}

// RetryConstantDelayStrategy defines the configuration for a constant delay retry strategy.
type RetryConstantDelayStrategy struct {
	// Count is the number of retry attempts to make after a failed request.
	Count uint `json:"count,omitempty"`
	// WaitTime is the duration (in seconds) to wait between retry attempts.
	WaitTime uint `json:"wait_time,omitempty"`
}

// ExponentialBackoffStrategy defines the configuration for an exponential delay retry strategy.
type ExponentialBackoffStrategy struct {
	// Count is the number of retry attempts to make after a failed request.
	Count uint `json:"count,omitempty"`
	// WaitTimeMin is the minimum duration (in seconds) to wait before the first retry attempt.
	WaitTimeMin uint `json:"wait_time_min,omitempty"`
	// WaitTimeMax is the maximum duration (in seconds) to wait between retry attempts, which increases exponentially.
	WaitTimeMax uint `json:"wait_time_max,omitempty"`
}

// DefaultRetryConditionStatus defines the default retry condition based on HTTP status codes and specific error codes in the response body.
//
// It matches resty.RetryConditionFunc and can be registered with
// Client.AddRetryConditions. A request is retried when:
//   - the request failed with a transport error, even without a response;
//   - the HTTP status code is 5xx, except 501 Not Implemented;
//   - the HTTP status code is 429 Too Many Requests;
//   - the response body carries the Tushare code CodeRateLimitExceeded.
//
// Any other Tushare business error is left to the caller without retrying.
//
// NOTE: The Tushare code is read from the response body bytes, so it is only
// detected while the body is still available, i.e. when the request does not
// use SetResult, SetResultError or SetResponseDoNotParse.
func DefaultRetryConditionStatus(res *resty.Response, err error) bool {
	// Transport errors (network failures, timeouts, ...) are retried even when
	// no response was received at all.
	if err != nil {
		return true
	}
	if res == nil {
		return false
	}

	if resty.RetryConditionStatus5XX(res, err) || resty.RetryConditionStatusTooManyRequests(res, err) {
		return true
	}

	// Tushare reports business errors in the body of an HTTP 200 response, so
	// the body is decoded into an APIError and only its code decides the retry.
	// Reading the body requires the request to be present; a response built by
	// hand has no body to inspect.
	if res.Request == nil {
		return false
	}

	var apiErr APIError
	// Bytes caches the body and keeps it readable for the caller, so the body
	// must not be closed here.
	if err := json.Unmarshal(res.Bytes(), &apiErr); err != nil {
		return false
	}

	return apiErr.Code == CodeRateLimitExceeded
}

// circuitBreakerPolicies converts the configured policies to the resty type.
// Returning nil keeps the resty default policy, which counts 5xx responses as
// failures.
func circuitBreakerPolicies(policies []CircuitBreakerPolicy) []resty.CircuitBreakerPolicy {
	if len(policies) == 0 {
		return nil
	}

	converted := make([]resty.CircuitBreakerPolicy, 0, len(policies))
	for _, policy := range policies {
		converted = append(converted, resty.CircuitBreakerPolicy(policy))
	}

	return converted
}

// -------------------------------------------------------------------------------------
// RateLimitConfig
// -------------------------------------------------------------------------------------

// RateLimitConfig holds the rate limit of the client, of an API or of a
// single request.
type RateLimitConfig struct {
	// RequestsPerMinute is the maximum number of requests allowed per minute.
	// A zero value falls back to DefaultRequestsPerMinute in the client
	// configuration, and in the options of a request it keeps the resolved
	// limit. An empty RateLimitConfig in the options of a request disables
	// both limits.
	RequestsPerMinute uint `json:"requests_per_minute,omitempty"`
	// RequestsPerDay limits requests per Beijing calendar day. Zero in an API
	// tier means no daily limit. In a request override, zero keeps the tier's
	// daily limit unless the entire RateLimitConfig is empty, which disables
	// both limits. The client configuration provides no daily fallback.
	RequestsPerDay uint `json:"requests_per_day,omitempty"`
}

// rateLimitTier is one tier of the rate limit of an API: the limit applies to
// an account with at least minPoints points. The tiers of an API are sorted by
// minPoints, the first one is the default tier.
type rateLimitTier struct {
	minPoints uint
	limit     RateLimitConfig
}

// apiRateLimits holds the rate limit tiers declared by each Tushare API. An
// API that is not listed falls back to the base rate limit of the client. A
// tier that declares no requests per minute falls back to the base rate limit
// of the client too, and a tier that declares no requests per day has no
// daily limit.
var apiRateLimits = map[string][]rateLimitTier{
	// stock_basic allows 50 requests per minute, see
	// https://tushare.pro/document/2?doc_id=25.
	stockBasicAPIName: {
		{limit: RateLimitConfig{RequestsPerMinute: 50}},
	},
	// daily allows 50 requests per minute with 120 points and 500 with 5000
	// points, see https://tushare.pro/document/2?doc_id=27.
	stockDailyBarAPIName: {
		{limit: RateLimitConfig{RequestsPerMinute: 50}},
		{minPoints: 5000, limit: RateLimitConfig{RequestsPerMinute: 500}},
	},
	// report_rc allows 10 requests per day with 2000 points, 100000 with 8000
	// points and no daily limit with 10000 points, it documents no requests
	// per minute, see https://tushare.pro/document/2?doc_id=292.
	stockAnalystEarningsForecastAPIName: {
		{limit: RateLimitConfig{RequestsPerDay: 10}},
		{minPoints: 8000, limit: RateLimitConfig{RequestsPerDay: 100000}},
		{minPoints: 10000, limit: RateLimitConfig{}},
	},
	// cyq_perf allows 20000 requests per day with 5000 points, 200000 with
	// 10000 points and no daily limit with 15000 points, it documents no
	// requests per minute, see https://tushare.pro/document/2?doc_id=293.
	stockDailyChipStatisticsAPIName: {
		{limit: RateLimitConfig{RequestsPerDay: 20000}},
		{minPoints: 10000, limit: RateLimitConfig{RequestsPerDay: 200000}},
		{minPoints: 15000, limit: RateLimitConfig{}},
	},
	// stk_holdernumber allows 200 requests per minute with the base points, see
	// https://tushare.pro/document/2?doc_id=166.
	stockShareholderCountAPIName: {
		{limit: RateLimitConfig{RequestsPerMinute: 200}},
	},
	// cyq_chips allows 200 requests per minute and 20000 requests per day with
	// 5000 points, 200000 requests per day with 10000 points and no daily
	// limit with 15000 points, see
	// https://tushare.pro/document/2?doc_id=294.
	// The higher tiers document no requests per minute, 200 is kept so that a
	// higher tier does not drop to the base rate limit of the client.
	stockDailyChipDistributionAPIName: {
		{limit: RateLimitConfig{RequestsPerMinute: 200, RequestsPerDay: 20000}},
		{minPoints: 10000, limit: RateLimitConfig{RequestsPerMinute: 200, RequestsPerDay: 200000}},
		{minPoints: 15000, limit: RateLimitConfig{RequestsPerMinute: 200}},
	},
	// slb_len allows 200 requests per minute with 2000 points, see
	// https://tushare.pro/document/2?doc_id=331.
	stockDailyMarginRefinancingSummaryAPIName: {
		{limit: RateLimitConfig{RequestsPerMinute: 200}},
	},
	// limit_list_d allows 200 requests per minute and 10000 requests per day
	// with 5000 points, 500 requests per minute and no daily limit with 8000
	// points, see https://tushare.pro/document/2?doc_id=298.
	stockDailyPriceLimitListAPIName: {
		{limit: RateLimitConfig{RequestsPerMinute: 200, RequestsPerDay: 10000}},
		{minPoints: 8000, limit: RateLimitConfig{RequestsPerMinute: 500}},
	},
	// kpl_list allows 200 requests per minute and 10000 requests per day with
	// 5000 points, 500 requests per minute and no daily limit with 8000
	// points, see https://tushare.pro/document/2?doc_id=347.
	stockDailyPriceLimitListKPLAPIName: {
		{limit: RateLimitConfig{RequestsPerMinute: 200, RequestsPerDay: 10000}},
		{minPoints: 8000, limit: RateLimitConfig{RequestsPerMinute: 500}},
	},
	// limit_list_ths allows 500 requests per minute with 8000 points, see
	// https://tushare.pro/document/2?doc_id=355.
	stockDailyPriceLimitListTHSAPIName: {
		{limit: RateLimitConfig{RequestsPerMinute: 500}},
	},
	// limit_step allows 500 requests per minute with 8000 points, see
	// https://tushare.pro/document/2?doc_id=356.
	stockDailyPriceLimitUpLadderAPIName: {
		{limit: RateLimitConfig{RequestsPerMinute: 500}},
	},
	// limit_cpt_list allows 500 requests per minute with 8000 points, see
	// https://tushare.pro/document/2?doc_id=357.
	stockDailyPriceLimitUpSectorListAPIName: {
		{limit: RateLimitConfig{RequestsPerMinute: 500}},
	},
	// ths_member allows 200 requests per minute with 6000 points, see
	// https://tushare.pro/document/2?doc_id=261.
	stockSectorMemberTHSAPIName: {
		{limit: RateLimitConfig{RequestsPerMinute: 200}},
	},
	// etf_basic documents no requests per minute with 5000 points and allows
	// 500 with 8000 points, see https://tushare.pro/document/2?doc_id=385.
	fundETFBasicAPIName: {
		{limit: RateLimitConfig{}},
		{minPoints: 8000, limit: RateLimitConfig{RequestsPerMinute: 500}},
	},
	// fund_portfolio allows 200 requests per minute with 5000 points and 500 with
	// 8000 points, see https://tushare.pro/document/2?doc_id=121.
	fundHoldingAPIName: {
		{limit: RateLimitConfig{RequestsPerMinute: 200}},
		{minPoints: 8000, limit: RateLimitConfig{RequestsPerMinute: 500}},
	},
	// cb_factor_pro allows 500 requests per minute with 8000 points, see
	// https://tushare.pro/document/2?doc_id=392.
	convertibleBondDailyTechnicalFactorsAPIName: {
		{limit: RateLimitConfig{RequestsPerMinute: 500}},
	},
	// fund_factor_pro allows 30 requests per minute with 5000 points and 500 with
	// 8000 points, see https://tushare.pro/document/2?doc_id=359.
	fundProDailyTechFactorsAPIName: {
		{limit: RateLimitConfig{RequestsPerMinute: 30}},
		{minPoints: 8000, limit: RateLimitConfig{RequestsPerMinute: 500}},
	},
	// idx_factor_pro allows 30 requests per minute with 5000 points and 500 with
	// 8000 points, see https://tushare.pro/document/2?doc_id=358.
	indexDailyTechnicalFactorsAPIName: {
		{limit: RateLimitConfig{RequestsPerMinute: 30}},
		{minPoints: 8000, limit: RateLimitConfig{RequestsPerMinute: 500}},
	},
	// idx_anns allows 50 requests per minute and 1000 requests per day, see
	// https://tushare.pro/document/2?doc_id=460.
	indexProviderAnnouncementAPIName: {
		{limit: RateLimitConfig{RequestsPerMinute: 50, RequestsPerDay: 1000}},
	},
	// shibor_lpr allows 500 requests per minute with 5000 points, the base
	// points document no requests per minute and 50 are assumed, see
	// https://tushare.pro/document/2?doc_id=151.
	cnlprAPIName: {
		{limit: RateLimitConfig{RequestsPerMinute: 50}},
		{minPoints: 5000, limit: RateLimitConfig{RequestsPerMinute: 500}},
	},
	// stk_mins allows 500 requests per minute and 300000 requests per day, see
	// https://tushare.pro/document/2?doc_id=370.
	stockMinuteBarAPIName: {
		{limit: RateLimitConfig{RequestsPerMinute: 500, RequestsPerDay: 300000}},
	},
	// rt_fut_min allows 500 requests per minute, see
	// https://tushare.pro/document/2?doc_id=340.
	futuresRealtimeMinuteBarAPIName: {
		{limit: RateLimitConfig{RequestsPerMinute: 500}},
	},
}

// -------------------------------------------------------------------------------------
// rate limiter context and implementation
// -------------------------------------------------------------------------------------

// rateLimitContextKey is the context key that carries the rate limit of a
// request.
type rateLimitContextKey struct{}

// rateLimit holds the rate limit resolved for a request.
type rateLimit struct {
	apiName string
	limit   RateLimitConfig
}

// rateLimitBucket identifies the token bucket of an API, every API and rate
// is counted on its own.
type rateLimitBucket struct {
	apiName           string
	requestsPerMinute uint
}

// withRateLimit returns a context that makes the rate limiter of the client
// apply the given limits to every attempt of the request, retries included.
func withRateLimit(ctx context.Context, apiName string, limit RateLimitConfig) context.Context {
	return context.WithValue(ctx, rateLimitContextKey{}, rateLimit{apiName: apiName, limit: limit})
}

// beijingZone is the zone of the daily counters. Tushare does not document
// when a daily limit resets, midnight in Beijing is assumed.
var beijingZone = time.FixedZone("CST", 8*60*60)

// dailyDate is the day of a daily counter in beijingZone.
type dailyDate struct {
	year  int
	month time.Month
	day   int
}

// minuteWaiters tracks each pending token wait by its own Done channel.
type minuteWaiters map[<-chan struct{}]context.CancelCauseFunc

// dailyCounter counts the requests an API made on a single day. Every limit
// of an API shares the counter, so changing the limit of a request does not
// hand out a fresh quota.
type dailyCounter struct {
	date    dailyDate
	used    uint
	waiters map[uint]minuteWaiters // Keyed by the daily limit of each wait.
}

// apiRateLimiter is the resty rate limiter of the client. It applies one
// token bucket per API and rate and one daily counter per API, and leaves the
// requests that carry no rate limit in their context untouched.
type apiRateLimiter struct {
	mu      sync.Mutex
	buckets map[rateLimitBucket]resty.RateLimiter
	daily   map[string]*dailyCounter
	now     func() time.Time
}

var _ resty.RateLimiter = (*apiRateLimiter)(nil)

func newAPIRateLimiter() *apiRateLimiter {
	return &apiRateLimiter{
		buckets: make(map[rateLimitBucket]resty.RateLimiter),
		daily:   make(map[string]*dailyCounter),
		now:     time.Now,
	}
}

// Allow implements resty.RateLimiter: it blocks until a token is available
// and returns an error wrapping resty.ErrRateLimitExceeded when the daily
// quota of the API is used up or when the context is done first.
func (l *apiRateLimiter) Allow(ctx context.Context) error {
	request, ok := ctx.Value(rateLimitContextKey{}).(rateLimit)
	if !ok {
		return nil
	}

	if err := ctx.Err(); err != nil {
		return rateLimitError(err)
	}

	limit := request.limit
	if limit.RequestsPerMinute > 0 {
		bucket := rateLimitBucket{apiName: request.apiName, requestsPerMinute: limit.RequestsPerMinute}
		if err := l.waitMinute(ctx, bucket, limit.RequestsPerDay); err != nil {
			return err
		}
	}

	if limit.RequestsPerDay > 0 {
		return l.consumeDaily(ctx, request.apiName, limit.RequestsPerDay)
	}

	return nil
}

// waitMinute lets another request interrupt the token wait when it spends
// the last daily slot, even if it uses a different minute bucket.
func (l *apiRateLimiter) waitMinute(ctx context.Context, bucket rateLimitBucket, perDay uint) error {
	if perDay == 0 {
		return l.limiter(bucket).Allow(ctx)
	}

	waitCtx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	done := waitCtx.Done()

	// Check and register under the same lock so no exhaustion is missed.
	l.mu.Lock()
	counter := l.dailyCounter(bucket.apiName)
	if counter.used >= perDay {
		l.mu.Unlock()
		return ErrDailyLimitExceeded
	}
	waiters := counter.waiters[perDay]
	if waiters == nil {
		waiters = make(minuteWaiters)
		counter.waiters[perDay] = waiters
	}
	waiters[done] = cancel
	l.mu.Unlock()

	err := l.limiter(bucket).Allow(waitCtx)

	l.mu.Lock()
	delete(waiters, done)
	if len(waiters) == 0 {
		delete(counter.waiters, perDay)
	}
	l.mu.Unlock()

	if context.Cause(waitCtx) == ErrDailyLimitExceeded {
		return ErrDailyLimitExceeded
	}
	return err
}

// consumeDaily counts one request of the API, it fails when the daily quota
// is used up or when the context is done. The date is read again under the
// lock, so a request that waited for a minute token across midnight counts
// for the new day, and checking the quota and counting the request in one
// step lets at most one request through for the last request of the quota.
func (l *apiRateLimiter) consumeDaily(ctx context.Context, apiName string, requestsPerDay uint) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return rateLimitError(err)
	}

	counter := l.dailyCounter(apiName)
	if counter.used >= requestsPerDay {
		return ErrDailyLimitExceeded
	}
	counter.used++
	for _, cancel := range counter.waiters[counter.used] {
		cancel(ErrDailyLimitExceeded)
	}

	return nil
}

// dailyCounter returns today's counter with the lock held. Pending minute
// waits carry over to the new day, but yesterday's usage does not.
func (l *apiRateLimiter) dailyCounter(apiName string) *dailyCounter {
	counter := l.daily[apiName]
	if counter == nil {
		counter = &dailyCounter{waiters: make(map[uint]minuteWaiters)}
		l.daily[apiName] = counter
	}
	year, month, day := l.now().In(beijingZone).Date()
	if date := (dailyDate{year: year, month: month, day: day}); counter.date != date {
		counter.date = date
		counter.used = 0
	}
	return counter
}

// rateLimitError preserves the error chain of the resty rate limiters.
func rateLimitError(err error) error {
	return fmt.Errorf("%w: %w", resty.ErrRateLimitExceeded, err)
}

func (l *apiRateLimiter) limiter(bucket rateLimitBucket) resty.RateLimiter {
	l.mu.Lock()
	defer l.mu.Unlock()

	if limiter, ok := l.buckets[bucket]; ok {
		return limiter
	}

	// A burst of 1 spreads the requests evenly over the minute.
	limiter := resty.NewRateLimitTokenBucket(float64(bucket.requestsPerMinute)/60, 1)
	l.buckets[bucket] = limiter

	return limiter
}

// -------------------------------------------------------------------------------------
// Request & RequestOption
// -------------------------------------------------------------------------------------

// Request describes a single Tushare API call.
type Request struct {
	// APIName is the name of the Tushare API, e.g. stock_basic.
	APIName string `json:"api_name"`
	// Params are the input parameters of the API. They are sent as the params
	// object of the request body, the json tags of the value, omitempty
	// included, decide which parameters are sent. A nil value sends an empty
	// params object, and the params of a paginated API carry the limit and the
	// offset of every page.
	Params any `json:"params"`
	// Fields limits the returned columns, all default columns are returned
	// when empty.
	Fields string `json:"fields"`

	// Paginate makes query fetch every page of the API and merge their items
	// into a single response. An API that fits in one call leaves it false.
	Paginate bool `json:"paginate,omitempty"`
	// PageSize is the number of rows of a page, it is sent as the limit
	// parameter of the API. A zero value sends no limit and lets the API
	// return as many rows as it allows.
	PageSize uint `json:"page_size,omitempty"`
	// Offset is the number of rows to skip, it is sent as the offset
	// parameter of the API. query advances it by the number of rows of every
	// page it fetches.
	Offset uint `json:"offset,omitempty"`
}

// RequestOption holds the options of a single request. Every API method
// takes them as a variadic list, a nil entry is ignored and the fields that
// are not set fall back to the configuration of the client.
type RequestOption struct {
	// Retry overrides the retry configuration of the client for this request.
	// It only applies when Disabled is true or a strategy is set.
	Retry RetryConfig `json:"retry,omitempty"`
	// RateLimit overrides the rate limit of the API for this request, a nil
	// value keeps the resolved limit, an empty value disables both limits and
	// a positive value overrides a single limit.
	RateLimit *RateLimitConfig `json:"rate_limit,omitempty"`
	// MaxPages limits the number of pages fetched by a paginated request, a
	// zero value does not limit them. query stops and returns the rows fetched
	// so far when the API still reports more rows after that many pages, the
	// response then keeps has_more.
	MaxPages uint `json:"max_pages,omitempty"`
}

// validate checks the options of a single request.
func (o *RequestOption) validate() error {
	return o.Retry.validate()
}

// mergeRequestOption validates the options of a request and merges them, the
// last option that sets a field wins.
func mergeRequestOption(opts []*RequestOption) (RequestOption, error) {
	var merged RequestOption

	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt.validate(); err != nil {
			return merged, fmt.Errorf("request options: %w", err)
		}
		if opt.Retry.isSet() {
			merged.Retry = opt.Retry
		}
		if opt.RateLimit != nil {
			merged.RateLimit = opt.RateLimit
		}
		if opt.MaxPages > 0 {
			merged.MaxPages = opt.MaxPages
		}
	}

	return merged, nil
}

// -------------------------------------------------------------------------------------
// APIError & Response
// -------------------------------------------------------------------------------------

// APIError is returned when the Tushare API answers with a non-zero code.
type APIError struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("tushare api error: code=%d, msg=%s", e.Code, e.Msg)
}

// Response is the raw Tushare API response.
type Response struct {
	Code int           `json:"code"`
	Msg  string        `json:"msg"`
	Data *ResponseData `json:"data"`
}

// ResponseData is the column oriented payload: the field names plus one slice
// of values per row.
type ResponseData struct {
	Fields []string `json:"fields"`
	Items  [][]any  `json:"items"`
	// HasMore reports whether the API has more rows than the ones returned.
	HasMore bool `json:"has_more"`
}

// Decode converts the rows into v, which must be a pointer to a slice of
// structs whose json tags match the requested fields.
func (r *Response) Decode(v any) error {
	if r.Data == nil {
		return nil
	}

	records := make([]map[string]any, 0, len(r.Data.Items))
	for _, item := range r.Data.Items {
		record := make(map[string]any, len(r.Data.Fields))
		for i, field := range r.Data.Fields {
			if i < len(item) {
				record[field] = item[i]
			}
		}
		records = append(records, record)
	}

	data, err := json.Marshal(records)
	if err != nil {
		return fmt.Errorf("tushare: marshal records: %w", err)
	}

	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("tushare: decode records: %w", err)
	}

	return nil
}
