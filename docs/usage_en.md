# Usage guide

[Home](../README_EN.md) · [API catalog and points](api_en.md) · [简体中文](usage.md)

[Queries](#queries) · [Error handling](#error-handling) · [Rate limits and points](#rate-limits-and-points) · [Retries and circuit breaker](#retries-and-circuit-breaker) · [Per-request options](#per-request-options) · [FAQ](#faq)

## Installation and setup

If you are starting in an empty directory, run `go mod init example.com/quotes` first. Use Go 1.27.5 or later and get a [TuShare token](https://tushare.pro/document/1?doc_id=39).

```bash
go get github.com/open-quant-cn/go-tushare/tushare
export TUSHARE_TOKEN="your_token"
```

Import `github.com/open-quant-cn/go-tushare/tushare` and read the token from the environment. Keep your token out of version control.

```go
api, err := tushare.New(tushare.ClientConfig{Token: os.Getenv("TUSHARE_TOKEN")})
if err != nil {
	log.Fatal(err)
}
defer api.Close()

ctx := context.Background()
```

Each query below uses this `api` and `ctx`. For a complete program, see the [quick start](../README_EN.md#quick-start).

## Queries

### Fetch daily prices

Get [unadjusted daily bars](https://tushare.pro/document/2?doc_id=27) for Ping An Bank. Use `YYYYMMDD` dates. TuShare omits days when trading was suspended.

```go
bars, err := api.Stock.DailyBar(ctx, &tushare.StockDailyBarParams{
	TSCode:    "000001.SZ",
	StartDate: "20250101",
	EndDate:   "20250110",
})
```

After checking `err`, iterate over `bars` and read the date, closing price, and volume from `bar.TradeDate`, `bar.Close`, and `bar.Vol`.

### List stocks

The [stock listings endpoint](https://tushare.pro/document/2?doc_id=25) requires 2,000 points. It returns currently listed stocks by default.

```go
stocks, err := api.Stock.StockBasic(ctx, &tushare.StockBasicParams{})
if err != nil {
	log.Fatal(err)
}
for _, stock := range stocks {
	fmt.Println(stock.TSCode, stock.Name, stock.ListDate)
}
```

### Filter stocks

Select stocks from two tickers that are listed on the Shenzhen main board and eligible for Shenzhen–Hong Kong Stock Connect.

```go
stocks, err := api.Stock.StockBasic(ctx, &tushare.StockBasicParams{
	TSCode:     "000001.SZ,600000.SH",
	Exchange:   tushare.ExchangeSZSE,
	Market:     tushare.StockBasicMarketMain,
	ListStatus: tushare.StockBasicListStatusListed,
	IsHS:       tushare.StockBasicIsHSShenzhen,
})
```

Separate multiple codes in `TSCode` with commas. The SDK omits empty filters and checks enum values before sending the request. Use the package constants for filters such as exchange and market.

### Select fields

Request only the stock code, name, and listing date to reduce the response size.

```go
stocks, err := api.Stock.StockBasic(ctx, &tushare.StockBasicParams{
	Fields: []string{
		tushare.StockBasicFieldTSCode,
		tushare.StockBasicFieldName,
		tushare.StockBasicFieldListDate,
	},
})
```

Omit `Fields` to get the default columns. Use the endpoint’s field constants. The SDK rejects unknown fields locally.

## Error handling

A nonzero TuShare response code produces a `*tushare.APIError`. Check `Code` and `Msg` for problems such as an invalid token or insufficient points. If TuShare reports a rate limit, the SDK applies the retry policy first.

Use `errors.Is` for local limits. Check the daily quota first because that error also matches `resty.ErrRateLimitExceeded`. This snippet requires the `errors` and `resty.dev/v3` imports.

```go
var apiErr *tushare.APIError
switch {
case errors.Is(err, tushare.ErrDailyLimitExceeded):
	log.Print("Daily quota exhausted")
case errors.Is(err, resty.ErrRateLimitExceeded):
	log.Print("Rate limit wait timed out")
case errors.As(err, &apiErr):
	log.Printf("TuShare error %d: %s", apiErr.Code, apiErr.Msg)
case err != nil:
	log.Print(err)
}
```

## Rate limits and points

The SDK uses each endpoint’s lowest points tier by default. If the endpoint has no per-minute rate, the client falls back to 50 requests per minute. Pass your account’s points to `WithPoints` to select the relevant tier for each endpoint.

```go
api, err := tushare.New(
	tushare.ClientConfig{Token: os.Getenv("TUSHARE_TOKEN")},
	tushare.WithPoints(8000),
)
```

`WithPoints` controls local limits only. TuShare determines your permissions. Per-request settings take precedence over the endpoint’s tier, followed by the client defaults.

### Daily quotas

Six endpoints have daily quotas by default. “Fallback” uses the client’s per-minute rate. “None” means the SDK does not count requests against a daily quota.

| Endpoint | Lowest tier (per minute / per day) | Higher tiers |
| --- | --- | --- |
| `report_rc` | fallback / 10 | 8000 → fallback / 100000, 10000 → fallback / none |
| `cyq_perf` | fallback / 20000 | 10000 → fallback / 200000, 15000 → fallback / none |
| `cyq_chips` | 200 / 20000 | 10000 → 200 / 200000, 15000 → 200 / none |
| `limit_list_d`, `kpl_list` | 200 / 10000 | 8000 → 500 / none |
| `idx_anns` | 50 / 1000 | fixed |

How the SDK counts requests

- Only positive daily quotas enable counting. Disabling the limit for a request skips both the check and the count.
- Exhausting a quota immediately returns `tushare.ErrDailyLimitExceeded` without retries, even for requests waiting for their per-minute allowance.
- Calls to the same endpoint share a counter. After two calls with a daily limit of two, raising the limit to three allows one more call.
- Each page and retry counts separately. A request blocked by the circuit breaker may still count. Once deducted, quota is never refunded.
- Counters reset at midnight Beijing time. Each client tracks usage independently in memory. Restarting the process clears its counters.

### Override only the daily quota

Suppose your account has 8,000 points and you created the client without `WithPoints`. Raise the daily quota for this `report_rc` call from 10 to 100,000 while keeping the existing per-minute rate.

```go
params := &tushare.StockAnalystEarningsForecastParams{TSCode: "000001.SZ"}
rows, err := api.Stock.AnalystEarningsForecast(ctx, params, &tushare.RequestOption{
	RateLimit: &tushare.RateLimitConfig{RequestsPerDay: 100000},
})
```

## Retries and circuit breaker

| Setting | Default |
| --- | --- |
| Endpoint | `https://api.tushare.pro` |
| Retries | Up to 3 retries with exponential backoff, starting at 1 second and capped at 30 seconds |
| Retry conditions | Transport errors, HTTP 5xx except 501, HTTP 429, TuShare rate limit code 40203 |
| Rate limit | Lowest tier for each endpoint, with a fallback of 50 requests per minute |
| Daily quota | Six endpoints have a quota. Exhaustion returns `tushare.ErrDailyLimitExceeded` immediately |
| Quota reset | Midnight Beijing time or process restart for local counters |
| Circuit breaker | Disabled |

The SDK returns other TuShare errors immediately.

### Client settings

Set a fallback rate of 30 requests per minute and retry up to five times with a delay starting at 2 seconds and capped at 60 seconds.

```go
api, err := tushare.New(
	tushare.ClientConfig{Token: os.Getenv("TUSHARE_TOKEN")},
	tushare.WithRateLimitConfig(tushare.RateLimitConfig{RequestsPerMinute: 30}),
	tushare.WithRetryConfig(tushare.RetryConfig{
		ExponentialBackoff: &tushare.ExponentialBackoffStrategy{
			Count:       5,
			WaitTimeMin: 2,
			WaitTimeMax: 60,
		},
	}),
)
```

| Option | Purpose |
| --- | --- |
| `WithToken` | Override the token in the client configuration |
| `WithHTTPURL` | Change the endpoint URL |
| `WithRetryConfig` | Configure retries or disable them with `RetryConfig{Disabled: true}` |
| `WithRateLimitConfig` | Set the fallback per-minute rate. Daily quotas are endpoint-specific |
| `WithPoints` | Select each endpoint’s rate tier based on your account’s points |
| `WithCircuitBreakerConfig` | Enable and configure the circuit breaker |

If both `ExponentialBackoff` and `ConstantDelay` are set, the SDK uses exponential backoff.

To enable the circuit breaker for all requests on a client, pass this option to `tushare.New`.

```go
tushare.WithCircuitBreakerConfig(tushare.CircuitBreakerConfig{
	Enabled: true,
	Count: &tushare.CircuitBreakerCount{
		FailureThreshold: 5,
		SuccessThreshold: 2,
		ResetTimeout:     30,
	},
})
```

## Per-request options

Override rate limits, retries, or pagination for one request. This example limits the query to 10 requests per minute and disables retries.

```go
params := &tushare.StockBasicParams{TSCode: "000001.SZ"}
stocks, err := api.Stock.StockBasic(ctx, params, &tushare.RequestOption{
	RateLimit: &tushare.RateLimitConfig{RequestsPerMinute: 10},
	Retry:     tushare.RetryConfig{Disabled: true},
})
```

- Positive `RateLimit` values override the per-minute and daily limits independently. Pass `&tushare.RateLimitConfig{}` to disable both local limits for this request.
- `Retry` can disable retries or set a retry strategy.
- `MaxPages` caps the number of pages for paginated endpoints. The SDK returns the rows fetched so far without an error when it reaches the cap. The default of zero means no cap.

If you pass multiple `*tushare.RequestOption` values, the last explicit setting for each option field takes precedence.

## FAQ

**Why can I fetch daily bars but get a permission error for stock listings?**

Daily bars offer trial access at 120 points. Stock listings require 2,000 points. Look up other requirements in the [API catalog](api_en.md).

**Does restarting my program reset my TuShare quota?**

Restarting clears the local counters. TuShare still enforces the quota recorded on its servers.

## Development

```bash
git clone git@github.com:open-quant-cn/go-tushare.git
cd go-tushare
go mod download
go test ./...
```

The module path is `github.com/open-quant-cn/go-tushare`, the code lives in the `tushare` directory, the import path is `github.com/open-quant-cn/go-tushare/tushare` and the package name is `tushare`.

Commit messages must follow [Conventional Commits](https://www.conventionalcommits.org). The repository ships a `commit-msg` hook that validates them. Run this once after cloning to enable it:

```bash
git config core.hooksPath .githooks
```

## License

### [MIT + No Capture License (`MITNC-1.1`)](../LICENSE)

**`NC` means No Capture — NOT Creative Commons NonCommercial.** Commercial use, forks, and resale are 100% free for everyone who is not an Excluded Party and complies with the license.

`MITNC-1.1` grants MIT-style rights to use, copy, modify, merge, publish, distribute, sublicense, and sell the project's code, research, prose, benchmarks, datasets, and weights. Copies and distributions must retain the copyright notice, full license, SPDX identifier, and applicable attribution and rights-management information.

The copyright holder reserves all reservable rights, including all text and data mining rights (EU Directive 2019/790, Art. 4(3)), against AI labs that qualify as Excluded Parties because they train on public works and impose asymmetric restrictions on public research or access. See [Section 2 of the license](../LICENSE) for definitions and exceptions.
