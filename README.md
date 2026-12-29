# go-tushare

**[DeClaude](#no-claude)**

[![codecov](https://codecov.io/gh/open-quant-cn/go-tushare/branch/main/graph/badge.svg)](https://codecov.io/gh/open-quant-cn/go-tushare/branch/main)

[English](README_EN.md) | 简体中文

用 Go 调 [TuShare](https://tushare.pro/) 拿金融数据，几行代码就能跑通。限流和失败重试已经内置，不用自己写。

## Features

- 接口清单透明：整理了 [TuShare 数据接口](https://tushare.pro/document/2) 里 10000 积分可用的 191 个接口，逐个标注实现情况，见[接口支持情况](#接口支持情况)
- 类型化返回：每个接口直接返回结构体切片，不用手动解析 JSON
- 自动限流：默认 50 次/分钟，接口自带限流要求时以接口为准；部分接口还有每日限额，用完立即报错，不会把账号刷爆
- 失败重试：网络错误、HTTP 5xx、HTTP 429 和接口返回的[频率超限](https://tushare.pro/document/2?doc_id=130)会自动指数退避重试
- 参数本地校验：填错枚举值或字段名直接报错，不浪费调用次数
- 单次请求可以单独覆盖限流和重试

## 快速开始

### 1. 安装

需要 Go 1.27.5 或更高版本。

```bash
go get github.com/open-quant-cn/go-tushare
```

### 2. 准备 Token

注册并登录 [TuShare](https://tushare.pro/)，在个人主页复制 Token。接口有积分要求，例如[股票列表](https://tushare.pro/document/2?doc_id=25)需要 2000 积分。

### 3. 第一个请求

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

	// 不传条件时，接口默认返回上市股票
	stocks, err := api.Stock.StockBasic(context.Background(), &tushare.StockBasicParams{})
	if err != nil {
		log.Fatal(err)
	}

	for _, stock := range stocks {
		fmt.Println(stock.TSCode, stock.Name, stock.ListDate)
	}
}
```

运行前先设置环境变量：`export TUSHARE_TOKEN=你的Token`。Token 建议放环境变量或配置文件，不要硬编码在代码里。

## 常见用法

下面示例里的 `ctx` 都来自 `context.Background()`。

### 按条件筛选

```go
stocks, err := api.Stock.StockBasic(ctx, &tushare.StockBasicParams{
	TSCode:     "000001.SZ,600000.SH",    // 股票代码，支持逗号分隔多个
	Exchange:   tushare.ExchangeSZSE,     // 交易所
	Market:     tushare.StockBasicMarketMain, // 市场
	ListStatus: tushare.StockBasicListStatusListed, // 上市状态
	IsHS:       tushare.StockBasicIsHSShenzhen, // 沪深港通标的
})
```

条件都可以留空，留空就不传给接口。可选值都是 `tushare` 包里的常量（`Exchange*`、`StockBasicMarket*`、`StockBasicListStatus*`、`StockBasicIsHS*`），填了非法值会在本地直接报错。参数含义见[股票列表接口文档](https://tushare.pro/document/2?doc_id=25)。

### 只取需要的字段

```go
stocks, err := api.Stock.StockBasic(ctx, &tushare.StockBasicParams{
	Fields: []string{
		tushare.StockBasicFieldTSCode,
		tushare.StockBasicFieldName,
		tushare.StockBasicFieldListDate,
	},
})
```

不填 `Fields` 时返回接口的全部默认字段。字段名用 `tushare.StockBasicField*` 常量，写错会直接报错。

### 处理错误

接口返回非 0 业务码时，错误是 `*tushare.APIError`：

```go
var apiErr *tushare.APIError
if errors.As(err, &apiErr) {
	log.Printf("接口报错：code=%d, msg=%s", apiErr.Code, apiErr.Msg)
}
```

Token 无效、积分不够都属于这种情况；频率超限会先自动重试，重试次数用完后也是它。

本地限流不经过接口，用 sentinel 错误区分：某个接口当天的次数用完返回 `tushare.ErrDailyLimitExceeded`（它同时满足 `errors.Is(err, resty.ErrRateLimitExceeded)`），不重试，由调用方决定何时再试；等分钟令牌超时返回的是 `resty.ErrRateLimitExceeded`。

## 默认行为

| 项目 | 默认值 |
| --- | --- |
| 请求地址 | `https://api.tushare.pro` |
| 重试 | 开启，指数退避：失败后最多重试 3 次，间隔 1 秒起，最长 30 秒 |
| 什么会重试 | 网络错误、HTTP 5xx（501 除外）、HTTP 429、接口返回频率超限（code 40203） |
| 限流 | 50 次/分钟，接口自带限流时以接口为准，默认取每个接口的最低积分档 |
| 每日限额 | 只有 6 个接口有，额度用完立即返回 `tushare.ErrDailyLimitExceeded` |
| 每日限额何时清零 | 北京时间自然日，进程内计数，重启清零 |
| 熔断 | 关闭 |

其他业务错误不重试，直接返回。

## 调整配置

### 客户端级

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

| 选项 | 作用 |
| --- | --- |
| `WithToken` | 覆盖配置里的 Token |
| `WithHTTPURL` | 换请求地址 |
| `WithRetryConfig` | 改重试；`RetryConfig{Disabled: true}` 表示关闭重试 |
| `WithRateLimitConfig` | 改兜底限流；只提供分钟兜底，不提供每日限额 |
| `WithPoints` | 设置账号积分，各接口按积分选限流档位 |
| `WithCircuitBreakerConfig` | 开启并配置熔断 |

同时配置两种重试策略（`ExponentialBackoff` 和 `ConstantDelay`）时，以指数退避为准。

熔断默认关闭，需要时这样开（对客户端的所有请求生效）：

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

### 单次请求级

```go
stocks, err := api.Stock.StockBasic(ctx, params, &tushare.RequestOption{
	RateLimit: &tushare.RateLimitConfig{RequestsPerMinute: 10},
	Retry:     tushare.RetryConfig{Disabled: true},
})
```

- `RateLimit`：这次调用单独限流；正值逐项覆盖已解析的限额，传 `&tushare.RateLimitConfig{}` 表示不限流。
- `Retry`：这次调用单独的重试配置。
- `MaxPages`：分页请求最多翻几页，取满就返回已取到的数据、不报错。

可以传多个 `*RequestOption`，后面的覆盖前面的。

**限流优先级**：单次请求 `RequestOption.RateLimit` > 接口自带限流（按 `WithPoints` 选档） > 客户端兜底限流。

### 按积分选档与每日限额

接口的限流按积分分档，默认取每个接口的最低档。提高限额有两种方式。

1. 创建客户端时用 `WithPoints` 设置积分，所有接口分别按自己的规则选档。
2. 单次调用传 `RequestOption.RateLimit`，直接指定这个接口的限额；只改日限额时保留已解析的分钟频率。

```go
api, err := tushare.New(
	tushare.ClientConfig{Token: os.Getenv("TUSHARE_TOKEN")},
	tushare.WithPoints(8000),
)
```

下面是独立示例。客户端使用默认最低档，账号实际有 8000 积分。这次调用将 `report_rc` 的日限额从 10 次提高到 100000 次。

```go
rows, err := api.Stock.AnalystEarningsForecast(ctx, params, &tushare.RequestOption{
	RateLimit: &tushare.RateLimitConfig{RequestsPerDay: 100000},
})
```

选项只调整 SDK 本地限流，实际权限由 TuShare 判断。

有每日限额的接口（其余接口不按天计数）：

| 接口 | 默认最低档（每分钟 / 每天） | 更高档 |
| --- | --- | --- |
| `report_rc` | 兜底 / 10 | 8000 → 兜底 / 100000，10000 → 兜底 / 不限 |
| `cyq_perf` | 兜底 / 20000 | 10000 → 兜底 / 200000，15000 → 兜底 / 不限 |
| `cyq_chips` | 200 / 20000 | 10000 → 200 / 200000，15000 → 200 / 不限 |
| `limit_list_d`、`kpl_list` | 200 / 10000 | 8000 → 500 / 不限 |
| `idx_anns` | 50 / 1000 | 固定 |

「兜底」指客户端的分钟频率，「不限」表示不启用日计数。

每日限额的计数口径：

- 只有配置了正数日限额的接口才计数，请求明确关闭日限额时既不检查也不累加。
- 额度用尽立即返回 `tushare.ErrDailyLimitExceeded`，不重试。正在等分钟令牌的请求达到各自的日限额时也会立即结束等待。
- 同一个接口的不同限值共享已用量：先用每天 2 次的配置放行两次，再改成每天 3 次，只能再放行一次。
- 分页的每一页、每次重试都各算一次；被熔断拦下的尝试也可能计入，放行后不退回额度。
- 按北京时间自然日切换，进程内计数；不同 Client 独立，重启清零，不跨进程共享。

## 接口支持情况

按 [TuShare 文档](https://tushare.pro/document/2)的分类整理，只列 10000 积分可以调用的接口，共 191 个，已下线的接口不列。

- 状态：✅ 已实现，⬜ 未实现
- 积分：接口的最低积分门槛。部分接口低档位只是试用，积分越高频次越高，10000 积分都能拿到正式权限
- 接口名链接到对应的 TuShare 文档，频次和限量以文档为准

### [股票数据](https://tushare.pro/document/2?doc_id=14)（92）
#### 基础数据
| 接口 | api_name | 积分 | 状态 |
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

#### 行情数据
| 接口 | api_name | 积分 | 状态 |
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

#### 财务数据
| 接口 | api_name | 积分 | 状态 |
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

#### 参考数据
| 接口 | api_name | 积分 | 状态 |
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

#### 特色数据
| 接口 | api_name | 积分 | 状态 |
| --- | --- | --- | --- |
| [券商盈利预测数据](https://tushare.pro/document/2?doc_id=292) | `report_rc` | 2000 | ✅ |
| [每日筹码及胜率](https://tushare.pro/document/2?doc_id=293) | `cyq_perf` | 5000 | ✅ |
| [每日筹码分布](https://tushare.pro/document/2?doc_id=294) | `cyq_chips` | 5000 | ✅ |
| [AH股比价](https://tushare.pro/document/2?doc_id=399) | `stk_ah_comparison` | 5000 | ✅ |
| [机构调研数据](https://tushare.pro/document/2?doc_id=275) | `stk_surv` | 5000 | ✅ |
| [神奇九转指标](https://tushare.pro/document/2?doc_id=364) | `stk_nineturn` | 6000 | ✅ |
| [券商月度金股](https://tushare.pro/document/2?doc_id=267) | `broker_recommend` | 6000 | ✅ |

#### 两融及转融通
| 接口 | api_name | 积分 | 状态 |
| --- | --- | --- | --- |
| [融资融券交易汇总](https://tushare.pro/document/2?doc_id=58) | `margin` | 2000 | ✅ |
| [融资融券交易明细](https://tushare.pro/document/2?doc_id=59) | `margin_detail` | 2000 | ✅ |
| [融资融券标的（盘前）](https://tushare.pro/document/2?doc_id=326) | `margin_secs` | 2000 | ✅ |
| [转融资交易汇总](https://tushare.pro/document/2?doc_id=331) | `slb_len` | 2000 | ✅ |
| [融资融券市场每日统计](https://tushare.pro/document/2?doc_id=539) | `margin_mkt_d` | 6000 | ✅ |
| [融资融券市场月度统计](https://tushare.pro/document/2?doc_id=540) | `margin_mkt_m` | 6000 | ✅ |
| [融资融券担保券统计](https://tushare.pro/document/2?doc_id=541) | `margin_coll` | 6000 | ✅ |

#### 资金流向数据
| 接口 | api_name | 积分 | 状态 |
| --- | --- | --- | --- |
| [大盘资金流向（DC）](https://tushare.pro/document/2?doc_id=345) | `moneyflow_mkt_dc` | 120 | ✅ |
| [个股资金流向](https://tushare.pro/document/2?doc_id=170) | `moneyflow` | 2000 | ✅ |
| [个股资金流向（DC）](https://tushare.pro/document/2?doc_id=349) | `moneyflow_dc` | 5000 | ✅ |
| [个股资金流向（THS）](https://tushare.pro/document/2?doc_id=348) | `moneyflow_ths` | 6000 | ✅ |
| [板块资金流向（THS)](https://tushare.pro/document/2?doc_id=371) | `moneyflow_cnt_ths` | 6000 | ✅ |
| [行业资金流向（THS）](https://tushare.pro/document/2?doc_id=343) | `moneyflow_ind_ths` | 6000 | ✅ |
| [板块资金流向（DC）](https://tushare.pro/document/2?doc_id=344) | `moneyflow_ind_dc` | 6000 | ✅ |

#### 打板专题数据
| 接口 | api_name | 积分 | 状态 |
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

### [ETF专题](https://tushare.pro/document/2?doc_id=384)（11）
| 接口 | api_name | 积分 | 状态 |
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

### [指数专题](https://tushare.pro/document/2?doc_id=93)（18）
| 接口 | api_name | 积分 | 状态 |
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

### [公募基金](https://tushare.pro/document/2?doc_id=18)（9）
| 接口 | api_name | 积分 | 状态 |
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

### [债券专题](https://tushare.pro/document/2?doc_id=184)（15）
| 接口 | api_name | 积分 | 状态 |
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

### [外汇数据](https://tushare.pro/document/2?doc_id=177)（6）
| 接口 | api_name | 积分 | 状态 |
| --- | --- | --- | --- |
| [人民币汇率中间价](https://tushare.pro/document/2?doc_id=517) | `fx_midrate` | 2000 | ✅ |
| [外汇基础信息（海外）](https://tushare.pro/document/2?doc_id=178) | `fx_obasic` | 2000 | ✅ |
| [外汇日线行情](https://tushare.pro/document/2?doc_id=179) | `fx_daily` | 2000 | ✅ |

#### 官方储备资产
| 接口 | api_name | 积分 | 状态 |
| --- | --- | --- | --- |
| [外汇储备](https://tushare.pro/document/2?doc_id=520) | `fx_reserves` | 5000 | ✅ |
| [黄金储备](https://tushare.pro/document/2?doc_id=521) | `gold_reserves` | 5000 | ✅ |
| [特别提款权](https://tushare.pro/document/2?doc_id=522) | `sdr_reserves` | 5000 | ✅ |

### [港股数据](https://tushare.pro/document/2?doc_id=190)（2）
| 接口 | api_name | 积分 | 状态 |
| --- | --- | --- | --- |
| [港股基础信息](https://tushare.pro/document/2?doc_id=191) | `hk_basic` | 2000 | ✅ |
| [港股交易日历](https://tushare.pro/document/2?doc_id=250) | `hk_tradecal` | 2000 | ✅ |

### [美股数据](https://tushare.pro/document/2?doc_id=251)（3）
| 接口 | api_name | 积分 | 状态 |
| --- | --- | --- | --- |
| [美股基础信息](https://tushare.pro/document/2?doc_id=252) | `us_basic` | 120 | ✅ |
| [美股交易日历](https://tushare.pro/document/2?doc_id=253) | `us_tradecal` | 5000 | ✅ |
| [美股ETF列表](https://tushare.pro/document/2?doc_id=504) | `us_etf_basic` | 5000 | ✅ |

### [宏观经济](https://tushare.pro/document/2?doc_id=147)（34）
#### 国内宏观
| 接口 | api_name | 积分 | 状态 |
| --- | --- | --- | --- |
| [中国经济数据发布日程](https://tushare.pro/document/2?doc_id=461) | `cn_schedule` | 2000 | ✅ |

#### 国内宏观 / 利率数据
| 接口 | api_name | 积分 | 状态 |
| --- | --- | --- | --- |
| [Shibor利率](https://tushare.pro/document/2?doc_id=149) | `shibor` | 120 | ✅ |
| [Shibor报价数据](https://tushare.pro/document/2?doc_id=150) | `shibor_quote` | 120 | ✅ |
| [LPR贷款基础利率](https://tushare.pro/document/2?doc_id=151) | `shibor_lpr` | 120 | ✅ |
| [Libor利率](https://tushare.pro/document/2?doc_id=152) | `libor` | 120 | ✅ |
| [Hibor利率](https://tushare.pro/document/2?doc_id=153) | `hibor` | 120 | ✅ |
| [温州民间借贷利率](https://tushare.pro/document/2?doc_id=173) | `wz_index` | 2000 | ✅ |
| [广州民间借贷利率](https://tushare.pro/document/2?doc_id=174) | `gz_index` | 2000 | ✅ |

#### 国内宏观 / 国民经济
| 接口 | api_name | 积分 | 状态 |
| --- | --- | --- | --- |
| [国内生产总值（GDP）](https://tushare.pro/document/2?doc_id=227) | `cn_gdp` | 600 | ✅ |

#### 国内宏观 / 价格指数
| 接口 | api_name | 积分 | 状态 |
| --- | --- | --- | --- |
| [居民消费价格指数（CPI）](https://tushare.pro/document/2?doc_id=228) | `cn_cpi` | 600 | ✅ |
| [工业生产者出厂价格指数（PPI）](https://tushare.pro/document/2?doc_id=245) | `cn_ppi` | 600 | ✅ |

#### 国内宏观 / 金融 / 货币供应量
| 接口 | api_name | 积分 | 状态 |
| --- | --- | --- | --- |
| [货币供应量（月）](https://tushare.pro/document/2?doc_id=242) | `cn_m` | 600 | ✅ |

#### 国内宏观 / 金融 / 社会融资
| 接口 | api_name | 积分 | 状态 |
| --- | --- | --- | --- |
| [社融增量（月度）](https://tushare.pro/document/2?doc_id=310) | `sf_month` | 2000 | ✅ |

#### 国内宏观 / 景气度
| 接口 | api_name | 积分 | 状态 |
| --- | --- | --- | --- |
| [采购经理指数（PMI）](https://tushare.pro/document/2?doc_id=325) | `cn_pmi` | 5000 | ✅ |

#### 国际宏观 / 美国利率
| 接口 | api_name | 积分 | 状态 |
| --- | --- | --- | --- |
| [国债收益率曲线利率](https://tushare.pro/document/2?doc_id=219) | `us_tycr` | 120 | ✅ |
| [国债实际收益率曲线利率](https://tushare.pro/document/2?doc_id=220) | `us_trycr` | 120 | ✅ |
| [短期国债利率](https://tushare.pro/document/2?doc_id=221) | `us_tbr` | 120 | ✅ |
| [国债长期利率](https://tushare.pro/document/2?doc_id=222) | `us_tltr` | 120 | ✅ |
| [国债长期利率平均值](https://tushare.pro/document/2?doc_id=223) | `us_trltr` | 120 | ✅ |

#### 国际宏观 / 美国景气度
| 接口 | api_name | 积分 | 状态 |
| --- | --- | --- | --- |
| [采购经理人指数](https://tushare.pro/document/2?doc_id=524) | `us_pmi` | 5000 | ✅ |

#### 国际宏观 / 美国国民经济
| 接口 | api_name | 积分 | 状态 |
| --- | --- | --- | --- |
| [美国劳工统计局BLS](https://tushare.pro/document/2?doc_id=526) | `us_unemployment` | 5000 | ✅ |
| [美国零售销售月度变化](https://tushare.pro/document/2?doc_id=527) | `us_rs` | 5000 | ✅ |
| [美国新房开工数量](https://tushare.pro/document/2?doc_id=528) | `us_hs` | 5000 | ✅ |
| [美国新发建筑许可](https://tushare.pro/document/2?doc_id=531) | `us_bp` | 5000 | ✅ |
| [美国职位空缺与劳动力流动调查](https://tushare.pro/document/2?doc_id=533) | `us_job_offers` | 5000 | ✅ |

#### 国际宏观 / 美国价格指数
| 接口 | api_name | 积分 | 状态 |
| --- | --- | --- | --- |
| [美国生产者价格指数](https://tushare.pro/document/2?doc_id=532) | `us_ppi` | 5000 | ✅ |

#### 国际宏观 / 韩国市场
| 接口 | api_name | 积分 | 状态 |
| --- | --- | --- | --- |
| [韩国股票市场趋势](https://tushare.pro/document/2?doc_id=509) | `stk_trend_kofia` | 5000 | ✅ |
| [韩国股票市场资金详情](https://tushare.pro/document/2?doc_id=510) | `stk_funding_kofia` | 5000 | ✅ |
| [韩国资产管理公司的AUM](https://tushare.pro/document/2?doc_id=511) | `fund_aum_amc_kofia` | 5000 | ✅ |
| [韩国投资资产类型的基金AUM](https://tushare.pro/document/2?doc_id=512) | `fund_aum_type_kofia` | 5000 | ✅ |
| [韩国基金资金流](https://tushare.pro/document/2?doc_id=513) | `fund_flow_kofia` | 5000 | ✅ |
| [韩国货币市场基金MMF](https://tushare.pro/document/2?doc_id=514) | `fund_mmf_kofia` | 5000 | ✅ |
| [韩国海外投资基金规模](https://tushare.pro/document/2?doc_id=516) | `fund_overseas_kofia` | 5000 | ✅ |
| [韩国分销渠道划分的销售余额](https://tushare.pro/document/2?doc_id=515) | `fund_sales_kofia` | 5000 | ✅ |

### [大模型语料](https://tushare.pro/document/2?doc_id=142)（1）
| 接口 | api_name | 积分 | 状态 |
| --- | --- | --- | --- |
| [金融科技发展奖获奖](https://tushare.pro/document/2?doc_id=534) | `fintech_award` | 免费 | ✅ |

## 未列入的接口

- 需单独开通权限（在[权限中心](https://tushare.pro/weborder/#/permission)申请或购买套餐）：51 个，主要是实时行情、港股和美股行情、大模型语料
- 只支持 Python SDK，HTTP 无法调取：[通用行情接口](https://tushare.pro/document/2?doc_id=109)、[复权行情](https://tushare.pro/document/2?doc_id=146)
- 文档未标注积分要求：[股票曾用名](https://tushare.pro/document/2?doc_id=100)、[沪深股通十大成交股](https://tushare.pro/document/2?doc_id=48)、[美国核心 PCE 物价指数](https://tushare.pro/document/2?doc_id=530)

## 本地开发

```bash
git clone git@github.com:open-quant-cn/go-tushare.git
cd go-tushare
go mod download
go test ./...
```

模块路径是 `github.com/open-quant-cn/go-tushare`，包名是 `tushare`。

提交信息必须符合 [Conventional Commits](https://www.conventionalcommits.org)，仓库自带 `commit-msg` hook 做校验。clone 之后执行一次下面的命令启用它：

```bash
git config core.hooksPath .githooks
```

## 许可证

### [MIT + No Capture License (`MITNC-1.1`)](LICENSE)

**`NC` 指 No Capture，与 Creative Commons 的 NonCommercial（非商业性使用）无关。** 只要不属于许可证定义的排除方（Excluded Party），并遵守许可条款，商用、Fork 仓库和转售均无需支付许可费。

本许可证授予与 MIT 类似的权利，允许使用、复制、修改、合并、发表、分发、再许可和销售本项目的代码、研究成果、文章、基准测试、数据集和模型权重等。复制或分发时须保留版权声明、完整许可证、SPDX 标识及相关署名和权利管理信息。

对于利用公开作品训练模型，却对公众施加不对等的研究或访问限制、因而被列为排除方的 AI 实验室，权利人保留所有可保留的权利，包括全部文本与数据挖掘权（欧盟指令 2019/790 第 4 条第 3 款）。排除方的定义和例外详见[许可证第 2 条](LICENSE)。

### No Claude

本项目默认拒绝由 Claude 生成的提交（Commit）、拉取请求（PR）和议题（Issue）。这是本项目的贡献规则。
