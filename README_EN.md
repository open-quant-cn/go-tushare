# go-tushare

**[DeClaude](#no-claude)**

[![codecov](https://codecov.io/gh/open-quant-cn/go-tushare/branch/main/graph/badge.svg)](https://codecov.io/gh/open-quant-cn/go-tushare/branch/main)

English | [简体中文](README.md)

Fetch financial data from [TuShare](https://tushare.pro/) in Go in a few lines of code. Rate limiting and retries are built in, so you do not have to write them yourself.

## Features

- Transparent coverage: the 191 interfaces of the [TuShare data APIs](https://tushare.pro/document/2) that a 10000-point account can call are listed with their implementation status, see [Interface support](#interface-support)
- Typed results: every interface returns a slice of structs, no manual JSON parsing
- Built-in rate limiting: 50 requests per minute by default, the limit declared by an interface wins; some interfaces also have a daily limit that fails as soon as it is used up, so your account is never burned
- Automatic retries: transport errors, HTTP 5xx, HTTP 429 and the [rate limit exceeded](https://tushare.pro/document/2?doc_id=130) code returned by the API are retried with exponential backoff
- Parameters are validated locally: an invalid enum value or field name fails immediately and costs no API call
- Rate limit and retry can be overridden per request

## Quick start

### 1. Install

Go 1.27.5 or later is required.

```bash
go get github.com/open-quant-cn/go-tushare
```

### 2. Get a token

Sign up and log in at [TuShare](https://tushare.pro/), then copy your token from your profile page. Every interface has a points requirement, for example [股票列表](https://tushare.pro/document/2?doc_id=25) needs 2000 points.

### 3. Your first request

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/open-quant-cn/go-tushare"
)

func main() {
	api, err := tushare.New(tushare.ClientConfig{
		Token: os.Getenv("TUSHARE_TOKEN"),
	})
	if err != nil {
		log.Fatal(err)
	}
	defer api.Close()

	// Without any filter, the API returns the listed stocks
	stocks, err := api.Stock.StockBasic(context.Background(), &tushare.StockBasicParams{})
	if err != nil {
		log.Fatal(err)
	}

	for _, stock := range stocks {
		fmt.Println(stock.TSCode, stock.Name, stock.ListDate)
	}
}
```

Set the environment variable before running: `export TUSHARE_TOKEN=your-token`. Keep the token in the environment or in a config file, do not hard-code it.

## Common usage

In the examples below, `ctx` comes from `context.Background()`.

### Filter

```go
stocks, err := api.Stock.StockBasic(ctx, &tushare.StockBasicParams{
	TSCode:     "000001.SZ,600000.SH",    // stock code, several codes separated by commas
	Exchange:   tushare.ExchangeSZSE,     // exchange
	Market:     tushare.StockBasicMarketMain, // market
	ListStatus: tushare.StockBasicListStatusListed, // listing status
	IsHS:       tushare.StockBasicIsHSShenzhen, // Stock Connect target
})
```

Every filter is optional, an empty one is not sent to the API. The accepted values are the constants of the `tushare` package (`Exchange*`, `StockBasicMarket*`, `StockBasicListStatus*`, `StockBasicIsHS*`), an invalid value fails locally. See the [股票列表 documentation](https://tushare.pro/document/2?doc_id=25) for the parameters.

### Request only the fields you need

```go
stocks, err := api.Stock.StockBasic(ctx, &tushare.StockBasicParams{
	Fields: []string{
		tushare.StockBasicFieldTSCode,
		tushare.StockBasicFieldName,
		tushare.StockBasicFieldListDate,
	},
})
```

Without `Fields`, every default column of the API is returned. Use the `tushare.StockBasicField*` constants, an unknown field fails locally.

### Handle errors

When the API answers with a non-zero code, the error is a `*tushare.APIError`:

```go
var apiErr *tushare.APIError
if errors.As(err, &apiErr) {
	log.Printf("api error: code=%d, msg=%s", apiErr.Code, apiErr.Msg)
}
```

An invalid token or missing points end up here; a rate limit exceeded is retried first and ends up here once the retries are used up.

Local rate limiting never reaches the API and uses sentinel errors: when the requests an interface allows per day are used up, the error is `tushare.ErrDailyLimitExceeded` (which also satisfies `errors.Is(err, resty.ErrRateLimitExceeded)`), it is not retried and the caller decides when to try again; a timeout while waiting for a minute token is `resty.ErrRateLimitExceeded`.

## Defaults

| Item | Default |
| --- | --- |
| Endpoint | `https://api.tushare.pro` |
| Retry | Enabled, exponential backoff: up to 3 retries after a failure, from 1 second to at most 30 seconds |
| What is retried | Transport errors, HTTP 5xx (except 501), HTTP 429, the API reporting a rate limit exceeded (code 40203) |
| Rate limit | 50 requests per minute, the limit declared by an interface wins, the lowest points tier of every interface by default |
| Daily limit | Only 6 interfaces have one, an exhausted quota returns `tushare.ErrDailyLimitExceeded` right away |
| When the daily limit resets | Midnight in Beijing, counted in process, cleared on restart |
| Circuit breaker | Disabled |

Any other business error is not retried and is returned as is.

## Configuration

### Client level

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
| `WithToken` | Overrides the token of the configuration |
| `WithHTTPURL` | Changes the endpoint |
| `WithRetryConfig` | Changes the retry; `RetryConfig{Disabled: true}` turns it off |
| `WithRateLimitConfig` | Changes the fallback rate limit; it only provides the fallback per minute, never a daily limit |
| `WithPoints` | Sets the points of the account, every interface selects its rate limit tier by points |
| `WithCircuitBreakerConfig` | Enables and configures the circuit breaker |

When both retry strategies (`ExponentialBackoff` and `ConstantDelay`) are configured, the exponential backoff wins.

The circuit breaker is disabled by default, enable it like this (it applies to every request of the client):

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

### Request level

```go
stocks, err := api.Stock.StockBasic(ctx, params, &tushare.RequestOption{
	RateLimit: &tushare.RateLimitConfig{RequestsPerMinute: 10},
	Retry:     tushare.RetryConfig{Disabled: true},
})
```

- `RateLimit`: the rate limit of this call; a positive value overrides a resolved limit field by field, `&tushare.RateLimitConfig{}` disables it.
- `Retry`: the retry configuration of this call.
- `MaxPages`: how many pages a paginated request fetches at most, it returns the rows fetched so far without an error.

Several `*RequestOption` can be passed, the last one that sets a field wins.

**Rate limit precedence**: `RequestOption.RateLimit` of the request > the limit declared by the API (the tier selected by `WithPoints`) > the fallback limit of the client.

### Points tiers and daily limits

The rate limit of an interface is tiered by points, the lowest tier of every interface is used by default. There are two ways to raise a limit.

1. Set the points with `WithPoints` when creating the client, every interface then selects its own tier.
2. Pass `RequestOption.RateLimit` for a single call to set the limit of that interface directly; changing only the daily limit keeps the resolved requests per minute.

```go
api, err := tushare.New(
	tushare.ClientConfig{Token: os.Getenv("TUSHARE_TOKEN")},
	tushare.WithPoints(8000),
)
```

In this separate example, the client uses the lowest tier by default, but the account has 8000 points. This call raises the daily limit for `report_rc` from 10 to 100000.

```go
rows, err := api.Stock.AnalystEarningsForecast(ctx, params, &tushare.RequestOption{
	RateLimit: &tushare.RateLimitConfig{RequestsPerDay: 100000},
})
```

The options only change the local rate limiting of the SDK, TuShare decides the actual permission.

Interfaces with a daily limit (the others are not counted per day):

| Interface | Lowest tier (per minute / per day) | Higher tiers |
| --- | --- | --- |
| `report_rc` | fallback / 10 | 8000 → fallback / 100000, 10000 → fallback / none |
| `cyq_perf` | fallback / 20000 | 10000 → fallback / 200000, 15000 → fallback / none |
| `cyq_chips` | 200 / 20000 | 10000 → 200 / 200000, 15000 → 200 / none |
| `limit_list_d`, `kpl_list` | 200 / 10000 | 8000 → 500 / none |
| `idx_anns` | 50 / 1000 | fixed |

"fallback" is the requests per minute of the client and "none" means no daily counting.

How the daily limit is counted:

- Only interfaces configured with a positive daily limit are counted, a request that turns the daily limit off is neither checked nor counted.
- An exhausted quota returns `tushare.ErrDailyLimitExceeded` immediately without retrying. Requests already waiting for a minute token stop waiting as soon as their own daily limit is reached.
- Different limits of the same interface share the usage: two requests allowed with a limit of 2 per day leave a single request with a limit of 3 per day.
- Every page and every retry counts once; an attempt the circuit breaker rejects may count too, and an allowed request is never refunded.
- The quota resets at midnight in Beijing and is counted in process: clients are independent, a restart clears it and it is not shared across processes.

## Interface support

Grouped like the [TuShare documentation](https://tushare.pro/document/2), listing only the interfaces a 10000-point account can call: 191 in total. Discontinued interfaces are not listed.

- Status: ✅ implemented, ⬜ not implemented
- Points: the minimum points required. For some interfaces the lower tier is a trial only, more points mean a higher frequency, and 10000 points always grants the full permission
- Interface names are TuShare's original Chinese names and link to the matching documentation, which is Chinese only; frequency and row limits are documented there

### [Stock Data](https://tushare.pro/document/2?doc_id=14) (92)
#### Basic Data
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [上市公司基本信息](https://tushare.pro/document/2?doc_id=112) | `stock_company` | 120 | ✅ |
| [IPO新股上市](https://tushare.pro/document/2?doc_id=123) | `new_share` | 120 | ✅ |
| [股票列表](https://tushare.pro/document/2?doc_id=25) | `stock_basic` | 2000 | ✅ |
| [交易日历](https://tushare.pro/document/2?doc_id=26) | `trade_cal` | 2000 | ✅ |
| [上市公司管理层](https://tushare.pro/document/2?doc_id=193) | `stk_managers` | 2000 | ✅ |
| [管理层薪酬和持股](https://tushare.pro/document/2?doc_id=194) | `stk_rewards` | 2000 | ✅ |
| [北交所新旧代码对照](https://tushare.pro/document/2?doc_id=375) | `bse_mapping` | 2000 | ✅ |
| [ST股票列表](https://tushare.pro/document/2?doc_id=397) | `stock_st` | 3000 | ✅ |
| [沪深港通股票列表](https://tushare.pro/document/2?doc_id=398) | `stock_hsgt` | 3000 | ✅ |
| [股票历史列表](https://tushare.pro/document/2?doc_id=262) | `bak_basic` | 5000 | ✅ |
| [ST风险警示板股票](https://tushare.pro/document/2?doc_id=423) | `st` | 6000 | ✅ |

#### Quotes
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [历史日线](https://tushare.pro/document/2?doc_id=27) | `daily` | 120 | ✅ |
| [周线行情](https://tushare.pro/document/2?doc_id=144) | `weekly` | 2000 | ✅ |
| [月线行情](https://tushare.pro/document/2?doc_id=145) | `monthly` | 2000 | ✅ |
| [周/月线行情(每日更新)](https://tushare.pro/document/2?doc_id=336) | `stk_weekly_monthly` | 2000 | ✅ |
| [周/月线复权行情(每日更新)](https://tushare.pro/document/2?doc_id=365) | `stk_week_month_adj` | 2000 | ✅ |
| [复权因子](https://tushare.pro/document/2?doc_id=28) | `adj_factor` | 2000 | ✅ |
| [每日指标](https://tushare.pro/document/2?doc_id=32) | `daily_basic` | 2000 | ✅ |
| [每日涨跌停价格](https://tushare.pro/document/2?doc_id=183) | `stk_limit` | 2000 | ✅ |
| [每日停复牌信息](https://tushare.pro/document/2?doc_id=214) | `suspend_d` | 2000 | ✅ |
| [备用行情](https://tushare.pro/document/2?doc_id=255) | `bak_daily` | 5000 | ✅ |

#### Financials
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [利润表](https://tushare.pro/document/2?doc_id=33) | `income` | 2000 | ✅ |
| [资产负债表](https://tushare.pro/document/2?doc_id=36) | `balancesheet` | 2000 | ✅ |
| [现金流量表](https://tushare.pro/document/2?doc_id=44) | `cashflow` | 2000 | ✅ |
| [业绩预告](https://tushare.pro/document/2?doc_id=45) | `forecast` | 2000 | ✅ |
| [业绩快报](https://tushare.pro/document/2?doc_id=46) | `express` | 2000 | ✅ |
| [分红送股数据](https://tushare.pro/document/2?doc_id=103) | `dividend` | 2000 | ✅ |
| [财务指标数据](https://tushare.pro/document/2?doc_id=79) | `fina_indicator` | 2000 | ✅ |
| [财务审计意见](https://tushare.pro/document/2?doc_id=80) | `fina_audit` | 2000 | ✅ |
| [主营业务构成](https://tushare.pro/document/2?doc_id=81) | `fina_mainbz` | 2000 | ✅ |
| [财报披露日期表](https://tushare.pro/document/2?doc_id=162) | `disclosure_date` | 2000 | ✅ |

#### Reference Data
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [前十大股东](https://tushare.pro/document/2?doc_id=61) | `top10_holders` | 2000 | ✅ |
| [前十大流通股东](https://tushare.pro/document/2?doc_id=62) | `top10_floatholders` | 2000 | ✅ |
| [股权质押统计数据](https://tushare.pro/document/2?doc_id=110) | `pledge_stat` | 2000 | ✅ |
| [股权质押明细数据](https://tushare.pro/document/2?doc_id=111) | `pledge_detail` | 2000 | ✅ |
| [股票回购](https://tushare.pro/document/2?doc_id=124) | `repurchase` | 2000 | ✅ |
| [大宗交易](https://tushare.pro/document/2?doc_id=161) | `block_trade` | 2000 | ✅ |
| [股东人数](https://tushare.pro/document/2?doc_id=166) | `stk_holdernumber` | 2000 | ✅ |
| [股东增减持](https://tushare.pro/document/2?doc_id=175) | `stk_holdertrade` | 2000 | ✅ |
| [股票增发](https://tushare.pro/document/2?doc_id=494) | `stk_seasoned` | 2000 | ✅ |
| [限售股解禁](https://tushare.pro/document/2?doc_id=160) | `share_float` | 5000 | ✅ |
| [个股异常波动](https://tushare.pro/document/2?doc_id=451) | `stk_shock` | 6000 | ✅ |
| [个股严重异常波动](https://tushare.pro/document/2?doc_id=452) | `stk_high_shock` | 6000 | ✅ |
| [交易所重点提示证券](https://tushare.pro/document/2?doc_id=453) | `stk_alert` | 6000 | ✅ |
| [境外投资者持股信息](https://tushare.pro/document/2?doc_id=559) | `fgn_hold` | 6000 | ✅ |
| [上市公司要约收购](https://tushare.pro/document/2?doc_id=560) | `tender_offer` | 6000 | ✅ |

#### Special Data
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [券商盈利预测数据](https://tushare.pro/document/2?doc_id=292) | `report_rc` | 2000 | ✅ |
| [每日筹码及胜率](https://tushare.pro/document/2?doc_id=293) | `cyq_perf` | 5000 | ✅ |
| [每日筹码分布](https://tushare.pro/document/2?doc_id=294) | `cyq_chips` | 5000 | ✅ |
| [AH股比价](https://tushare.pro/document/2?doc_id=399) | `stk_ah_comparison` | 5000 | ✅ |
| [机构调研数据](https://tushare.pro/document/2?doc_id=275) | `stk_surv` | 5000 | ✅ |
| [神奇九转指标](https://tushare.pro/document/2?doc_id=364) | `stk_nineturn` | 6000 | ✅ |
| [券商月度金股](https://tushare.pro/document/2?doc_id=267) | `broker_recommend` | 6000 | ✅ |

#### Margin & Securities Lending
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [融资融券交易汇总](https://tushare.pro/document/2?doc_id=58) | `margin` | 2000 | ✅ |
| [融资融券交易明细](https://tushare.pro/document/2?doc_id=59) | `margin_detail` | 2000 | ✅ |
| [融资融券标的（盘前）](https://tushare.pro/document/2?doc_id=326) | `margin_secs` | 2000 | ✅ |
| [转融资交易汇总](https://tushare.pro/document/2?doc_id=331) | `slb_len` | 2000 | ✅ |
| [融资融券市场每日统计](https://tushare.pro/document/2?doc_id=539) | `margin_mkt_d` | 6000 | ✅ |
| [融资融券市场月度统计](https://tushare.pro/document/2?doc_id=540) | `margin_mkt_m` | 6000 | ✅ |
| [融资融券担保券统计](https://tushare.pro/document/2?doc_id=541) | `margin_coll` | 6000 | ✅ |

#### Money Flow
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [大盘资金流向（DC）](https://tushare.pro/document/2?doc_id=345) | `moneyflow_mkt_dc` | 120 | ✅ |
| [个股资金流向](https://tushare.pro/document/2?doc_id=170) | `moneyflow` | 2000 | ✅ |
| [个股资金流向（DC）](https://tushare.pro/document/2?doc_id=349) | `moneyflow_dc` | 5000 | ✅ |
| [个股资金流向（THS）](https://tushare.pro/document/2?doc_id=348) | `moneyflow_ths` | 6000 | ✅ |
| [板块资金流向（THS)](https://tushare.pro/document/2?doc_id=371) | `moneyflow_cnt_ths` | 6000 | ✅ |
| [行业资金流向（THS）](https://tushare.pro/document/2?doc_id=343) | `moneyflow_ind_ths` | 6000 | ✅ |
| [板块资金流向（DC）](https://tushare.pro/document/2?doc_id=344) | `moneyflow_ind_dc` | 6000 | ✅ |

#### Limit-Up Theme
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [龙虎榜每日统计单](https://tushare.pro/document/2?doc_id=106) | `top_list` | 2000 | ✅ |
| [龙虎榜机构交易单](https://tushare.pro/document/2?doc_id=107) | `top_inst` | 5000 | ✅ |
| [涨跌停和炸板数据](https://tushare.pro/document/2?doc_id=298) | `limit_list_d` | 5000 | ✅ |
| [市场游资最全名录](https://tushare.pro/document/2?doc_id=311) | `hm_list` | 5000 | ✅ |
| [榜单数据（KP）](https://tushare.pro/document/2?doc_id=347) | `kpl_list` | 5000 | ✅ |
| [题材成分（KP）](https://tushare.pro/document/2?doc_id=351) | `kpl_concept_cons` | 5000 | ✅ |
| [TS概念板块分类](https://tushare.pro/document/2?doc_id=555) | `ts_index` | 6000 | ✅ |
| [TS概念板块成分](https://tushare.pro/document/2?doc_id=557) | `ts_member` | 6000 | ✅ |
| [TS概念板块行情](https://tushare.pro/document/2?doc_id=556) | `ts_daily` | 6000 | ✅ |
| [THS概念板块分类](https://tushare.pro/document/2?doc_id=259) | `ths_index` | 6000 | ✅ |
| [THS概念板块行情](https://tushare.pro/document/2?doc_id=260) | `ths_daily` | 6000 | ✅ |
| [THS概念板块成分](https://tushare.pro/document/2?doc_id=261) | `ths_member` | 6000 | ✅ |
| [DC概念板块分类](https://tushare.pro/document/2?doc_id=362) | `dc_index` | 6000 | ✅ |
| [DC概念板块成分](https://tushare.pro/document/2?doc_id=363) | `dc_member` | 6000 | ✅ |
| [DC概念板块行情](https://tushare.pro/document/2?doc_id=382) | `dc_daily` | 6000 | ✅ |
| [THS热榜](https://tushare.pro/document/2?doc_id=320) | `ths_hot` | 6000 | ✅ |
| [TDX概念板块分类](https://tushare.pro/document/2?doc_id=376) | `tdx_index` | 6000 | ✅ |
| [TDX概念板块成分](https://tushare.pro/document/2?doc_id=377) | `tdx_member` | 6000 | ✅ |
| [TDX概念板块行情](https://tushare.pro/document/2?doc_id=378) | `tdx_daily` | 6000 | ✅ |
| [概念成分（KP）](https://tushare.pro/document/2?doc_id=561) | `kpl_member` | 6000 | ✅ |
| [THS涨跌停榜单](https://tushare.pro/document/2?doc_id=355) | `limit_list_ths` | 8000 | ✅ |
| [涨停股票连板天梯](https://tushare.pro/document/2?doc_id=356) | `limit_step` | 8000 | ✅ |
| [涨停最强板块统计](https://tushare.pro/document/2?doc_id=357) | `limit_cpt_list` | 8000 | ✅ |
| [DC热榜](https://tushare.pro/document/2?doc_id=321) | `dc_hot` | 8000 | ✅ |
| [游资交易每日明细](https://tushare.pro/document/2?doc_id=312) | `hm_detail` | 10000 | ✅ |

### [ETF](https://tushare.pro/document/2?doc_id=384) (11)
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [ETF复权因子](https://tushare.pro/document/2?doc_id=199) | `fund_adj` | 2000 | ✅ |
| [ETF每日涨跌停价格](https://tushare.pro/document/2?doc_id=491) | `etf_limit` | 2000 | ✅ |
| [ETF基本信息](https://tushare.pro/document/2?doc_id=385) | `etf_basic` | 5000 | ✅ |
| [ETF日线行情](https://tushare.pro/document/2?doc_id=127) | `fund_daily` | 5000 | ✅ |
| [技术面因子(专业版)](https://tushare.pro/document/2?doc_id=359) | `fund_factor_pro` | 5000 | ✅ |
| [ETF跟踪指数](https://tushare.pro/document/2?doc_id=386) | `etf_index` | 8000 | ✅ |
| [ETF份额规模](https://tushare.pro/document/2?doc_id=408) | `etf_share_size` | 8000 | ✅ |
| [每日篮子组合(沪市PCF）](https://tushare.pro/document/2?doc_id=471) | `etf_sh_cons` | 8000 | ✅ |
| [每日篮子组合(深市PCF）](https://tushare.pro/document/2?doc_id=472) | `etf_sz_cons` | 8000 | ✅ |
| [ETF申赎清单明细(沪市)](https://tushare.pro/document/2?doc_id=535) | `etf_bs_sh_detail` | 8000 | ✅ |
| [ETF申赎清单明细(深市)](https://tushare.pro/document/2?doc_id=536) | `etf_bs_sz_detail` | 8000 | ✅ |

### [Indices](https://tushare.pro/document/2?doc_id=93) (18)
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [指数周线行情](https://tushare.pro/document/2?doc_id=171) | `index_weekly` | 600 | ✅ |
| [指数月线行情](https://tushare.pro/document/2?doc_id=172) | `index_monthly` | 600 | ✅ |
| [沪深市场每日交易统计](https://tushare.pro/document/2?doc_id=215) | `daily_info` | 600 | ✅ |
| [指数基本信息](https://tushare.pro/document/2?doc_id=94) | `index_basic` | 2000 | ✅ |
| [指数日线行情](https://tushare.pro/document/2?doc_id=95) | `index_daily` | 2000 | ✅ |
| [指数成分和权重](https://tushare.pro/document/2?doc_id=96) | `index_weight` | 2000 | ✅ |
| [大盘指数每日指标](https://tushare.pro/document/2?doc_id=128) | `index_dailybasic` | 2000 | ✅ |
| [申万行业分类](https://tushare.pro/document/2?doc_id=181) | `index_classify` | 2000 | ✅ |
| [申万行业成分（分级）](https://tushare.pro/document/2?doc_id=335) | `index_member_all` | 2000 | ✅ |
| [深圳市场每日交易情况](https://tushare.pro/document/2?doc_id=268) | `sz_daily_info` | 2000 | ✅ |
| [申万日线行情](https://tushare.pro/document/2?doc_id=327) | `sw_daily` | 5000 | ✅ |
| [中信行业成分](https://tushare.pro/document/2?doc_id=373) | `ci_index_member` | 5000 | ✅ |
| [中信行业指数日行情](https://tushare.pro/document/2?doc_id=308) | `ci_daily` | 5000 | ✅ |
| [指数技术面因子(专业版)](https://tushare.pro/document/2?doc_id=358) | `idx_factor_pro` | 5000 | ✅ |
| [美股恐慌指数行情](https://tushare.pro/document/2?doc_id=498) | `vix_index` | 5000 | ✅ |
| [国际主要指数](https://tushare.pro/document/2?doc_id=211) | `index_global` | 6000 | ✅ |
| [指数公司公告](https://tushare.pro/document/2?doc_id=460) | `idx_anns` | 6000 | ✅ |
| [中信指数日度成分权重](https://tushare.pro/document/2?doc_id=518) | `ci_index_weight_d` | 10000 | ✅ |

### [Mutual Funds](https://tushare.pro/document/2?doc_id=18) (9)
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [基金分红](https://tushare.pro/document/2?doc_id=120) | `fund_div` | 400 | ✅ |
| [基金经理](https://tushare.pro/document/2?doc_id=208) | `fund_manager` | 500 | ✅ |
| [基金管理人](https://tushare.pro/document/2?doc_id=118) | `fund_company` | 1500 | ✅ |
| [基金列表](https://tushare.pro/document/2?doc_id=19) | `fund_basic` | 2000 | ✅ |
| [基金规模](https://tushare.pro/document/2?doc_id=207) | `fund_share` | 2000 | ✅ |
| [基金净值](https://tushare.pro/document/2?doc_id=119) | `fund_nav` | 2000 | ✅ |
| [基金业绩基准](https://tushare.pro/document/2?doc_id=462) | `mkt_idx_bmk` | 5000 | ✅ |
| [基金持仓](https://tushare.pro/document/2?doc_id=121) | `fund_portfolio` | 5000 | ✅ |
| [新发基金申报数据](https://tushare.pro/document/2?doc_id=537) | `csrc_fund_new` | 5000 | ✅ |

### [Bonds](https://tushare.pro/document/2?doc_id=184) (15)
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [柜台流通式债券报价](https://tushare.pro/document/2?doc_id=322) | `bc_otcqt` | 500 | ✅ |
| [柜台流通式债券最优报价](https://tushare.pro/document/2?doc_id=323) | `bc_bestotcqt` | 500 | ✅ |
| [可转债历史日线](https://tushare.pro/document/2?doc_id=187) | `cb_daily` | 2000 | ✅ |
| [可转债基础信息](https://tushare.pro/document/2?doc_id=185) | `cb_basic` | 2000 | ✅ |
| [可转债发行](https://tushare.pro/document/2?doc_id=186) | `cb_issue` | 2000 | ✅ |
| [可转债转股结果](https://tushare.pro/document/2?doc_id=247) | `cb_share` | 2000 | ✅ |
| [可转债债券评级](https://tushare.pro/document/2?doc_id=458) | `cb_rating` | 2000 | ✅ |
| [债券回购日行情](https://tushare.pro/document/2?doc_id=256) | `repo_daily` | 2000 | ✅ |
| [全球财经事件](https://tushare.pro/document/2?doc_id=233) | `eco_cal` | 2000 | ✅ |
| [可转债赎回信息](https://tushare.pro/document/2?doc_id=269) | `cb_call` | 5000 | ✅ |
| [可转债票面利率](https://tushare.pro/document/2?doc_id=305) | `cb_rate` | 5000 | ✅ |
| [可转债十大持有人](https://tushare.pro/document/2?doc_id=459) | `top10_cb_holders` | 5000 | ✅ |
| [大宗交易](https://tushare.pro/document/2?doc_id=271) | `bond_blk` | 5000 | ✅ |
| [大宗交易明细](https://tushare.pro/document/2?doc_id=272) | `bond_blk_detail` | 5000 | ✅ |
| [可转债技术面因子(专业版)](https://tushare.pro/document/2?doc_id=392) | `cb_factor_pro` | 8000 | ✅ |

### [FX](https://tushare.pro/document/2?doc_id=177) (6)
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [人民币汇率中间价](https://tushare.pro/document/2?doc_id=517) | `fx_midrate` | 2000 | ✅ |
| [外汇基础信息（海外）](https://tushare.pro/document/2?doc_id=178) | `fx_obasic` | 2000 | ✅ |
| [外汇日线行情](https://tushare.pro/document/2?doc_id=179) | `fx_daily` | 2000 | ✅ |

#### Official Reserves
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [外汇储备](https://tushare.pro/document/2?doc_id=520) | `fx_reserves` | 5000 | ✅ |
| [黄金储备](https://tushare.pro/document/2?doc_id=521) | `gold_reserves` | 5000 | ✅ |
| [特别提款权](https://tushare.pro/document/2?doc_id=522) | `sdr_reserves` | 5000 | ✅ |

### [Hong Kong Stocks](https://tushare.pro/document/2?doc_id=190) (2)
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [港股基础信息](https://tushare.pro/document/2?doc_id=191) | `hk_basic` | 2000 | ✅ |
| [港股交易日历](https://tushare.pro/document/2?doc_id=250) | `hk_tradecal` | 2000 | ✅ |

### [US Stocks](https://tushare.pro/document/2?doc_id=251) (3)
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [美股基础信息](https://tushare.pro/document/2?doc_id=252) | `us_basic` | 120 | ✅ |
| [美股交易日历](https://tushare.pro/document/2?doc_id=253) | `us_tradecal` | 5000 | ✅ |
| [美股ETF列表](https://tushare.pro/document/2?doc_id=504) | `us_etf_basic` | 5000 | ✅ |

### [Macroeconomics](https://tushare.pro/document/2?doc_id=147) (34)
#### China Macro
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [中国经济数据发布日程](https://tushare.pro/document/2?doc_id=461) | `cn_schedule` | 2000 | ✅ |

#### China Macro / Interest Rates
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [Shibor利率](https://tushare.pro/document/2?doc_id=149) | `shibor` | 120 | ✅ |
| [Shibor报价数据](https://tushare.pro/document/2?doc_id=150) | `shibor_quote` | 120 | ✅ |
| [LPR贷款基础利率](https://tushare.pro/document/2?doc_id=151) | `shibor_lpr` | 120 | ✅ |
| [Libor利率](https://tushare.pro/document/2?doc_id=152) | `libor` | 120 | ✅ |
| [Hibor利率](https://tushare.pro/document/2?doc_id=153) | `hibor` | 120 | ✅ |
| [温州民间借贷利率](https://tushare.pro/document/2?doc_id=173) | `wz_index` | 2000 | ✅ |
| [广州民间借贷利率](https://tushare.pro/document/2?doc_id=174) | `gz_index` | 2000 | ✅ |

#### China Macro / National Accounts
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [国内生产总值（GDP）](https://tushare.pro/document/2?doc_id=227) | `cn_gdp` | 600 | ✅ |

#### China Macro / Price Indices
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [居民消费价格指数（CPI）](https://tushare.pro/document/2?doc_id=228) | `cn_cpi` | 600 | ✅ |
| [工业生产者出厂价格指数（PPI）](https://tushare.pro/document/2?doc_id=245) | `cn_ppi` | 600 | ✅ |

#### China Macro / Finance / Money Supply
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [货币供应量（月）](https://tushare.pro/document/2?doc_id=242) | `cn_m` | 600 | ✅ |

#### China Macro / Finance / Social Financing
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [社融增量（月度）](https://tushare.pro/document/2?doc_id=310) | `sf_month` | 2000 | ✅ |

#### China Macro / Business Sentiment
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [采购经理指数（PMI）](https://tushare.pro/document/2?doc_id=325) | `cn_pmi` | 5000 | ✅ |

#### Global Macro / US Rates
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [国债收益率曲线利率](https://tushare.pro/document/2?doc_id=219) | `us_tycr` | 120 | ✅ |
| [国债实际收益率曲线利率](https://tushare.pro/document/2?doc_id=220) | `us_trycr` | 120 | ✅ |
| [短期国债利率](https://tushare.pro/document/2?doc_id=221) | `us_tbr` | 120 | ✅ |
| [国债长期利率](https://tushare.pro/document/2?doc_id=222) | `us_tltr` | 120 | ✅ |
| [国债长期利率平均值](https://tushare.pro/document/2?doc_id=223) | `us_trltr` | 120 | ✅ |

#### Global Macro / US Sentiment
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [采购经理人指数](https://tushare.pro/document/2?doc_id=524) | `us_pmi` | 5000 | ✅ |

#### Global Macro / US National Accounts
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [美国劳工统计局BLS](https://tushare.pro/document/2?doc_id=526) | `us_unemployment` | 5000 | ✅ |
| [美国零售销售月度变化](https://tushare.pro/document/2?doc_id=527) | `us_rs` | 5000 | ✅ |
| [美国新房开工数量](https://tushare.pro/document/2?doc_id=528) | `us_hs` | 5000 | ✅ |
| [美国新发建筑许可](https://tushare.pro/document/2?doc_id=531) | `us_bp` | 5000 | ✅ |
| [美国职位空缺与劳动力流动调查](https://tushare.pro/document/2?doc_id=533) | `us_job_offers` | 5000 | ✅ |

#### Global Macro / US Price Indices
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [美国生产者价格指数](https://tushare.pro/document/2?doc_id=532) | `us_ppi` | 5000 | ✅ |

#### Global Macro / Korea
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [韩国股票市场趋势](https://tushare.pro/document/2?doc_id=509) | `stk_trend_kofia` | 5000 | ✅ |
| [韩国股票市场资金详情](https://tushare.pro/document/2?doc_id=510) | `stk_funding_kofia` | 5000 | ✅ |
| [韩国资产管理公司的AUM](https://tushare.pro/document/2?doc_id=511) | `fund_aum_amc_kofia` | 5000 | ✅ |
| [韩国投资资产类型的基金AUM](https://tushare.pro/document/2?doc_id=512) | `fund_aum_type_kofia` | 5000 | ✅ |
| [韩国基金资金流](https://tushare.pro/document/2?doc_id=513) | `fund_flow_kofia` | 5000 | ✅ |
| [韩国货币市场基金MMF](https://tushare.pro/document/2?doc_id=514) | `fund_mmf_kofia` | 5000 | ✅ |
| [韩国海外投资基金规模](https://tushare.pro/document/2?doc_id=516) | `fund_overseas_kofia` | 5000 | ✅ |
| [韩国分销渠道划分的销售余额](https://tushare.pro/document/2?doc_id=515) | `fund_sales_kofia` | 5000 | ✅ |

### [LLM Corpus](https://tushare.pro/document/2?doc_id=142) (1)
| Interface | api_name | Points | Status |
| --- | --- | --- | --- |
| [金融科技发展奖获奖](https://tushare.pro/document/2?doc_id=534) | `fintech_award` | Free | ✅ |

## Interfaces not listed

- Separate permission required (apply or buy a plan in the [permission center](https://tushare.pro/weborder/#/permission)): 51 interfaces, mostly real-time quotes, Hong Kong and US quotes, and the LLM corpus
- Python SDK only, not callable over HTTP: [通用行情接口](https://tushare.pro/document/2?doc_id=109), [复权行情](https://tushare.pro/document/2?doc_id=146)
- No points requirement documented: [股票曾用名](https://tushare.pro/document/2?doc_id=100), [沪深股通十大成交股](https://tushare.pro/document/2?doc_id=48), [美国核心 PCE 物价指数](https://tushare.pro/document/2?doc_id=530)

## Development

```bash
git clone git@github.com:open-quant-cn/go-tushare.git
cd go-tushare
go mod download
go test ./...
```

The module path is `github.com/open-quant-cn/go-tushare`, and the package name is `tushare`.

Commit messages must follow [Conventional Commits](https://www.conventionalcommits.org); the repository ships a `commit-msg` hook that validates them. Run this once after cloning to enable it:

```bash
git config core.hooksPath .githooks
```

## License

### [MIT + No Capture License (`MITNC-1.1`)](LICENSE)

**`NC` means No Capture — NOT Creative Commons NonCommercial.** Commercial use, forks, and resale are 100% free for everyone who is not an Excluded Party and complies with the license.

`MITNC-1.1` grants MIT-style rights to use, copy, modify, merge, publish, distribute, sublicense, and sell the project's code, research, prose, benchmarks, datasets, and weights. Copies and distributions must retain the copyright notice, full license, SPDX identifier, and applicable attribution and rights-management information.

The copyright holder reserves all reservable rights, including all text and data mining rights (EU Directive 2019/790, Art. 4(3)), against AI labs that qualify as Excluded Parties because they train on public works and impose asymmetric restrictions on public research or access. See [Section 2 of the license](LICENSE) for definitions and exceptions.

### No Claude

As a project contribution policy, we reject Claude-generated commits, pull requests (PRs), and issues by default.
