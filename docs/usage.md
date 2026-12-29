# 使用指南

[返回首页](../README.md) · [接口清单与积分要求](api.md) · [English](usage_en.md)

[查询数据](#查询数据) · [处理错误](#处理错误) · [限流与积分](#限流与积分) · [重试与熔断](#重试与熔断) · [单次请求](#单次请求) · [常见问题](#常见问题)

## 安装与初始化

如果从空目录开始，先运行 `go mod init example.com/quotes` 创建模块。使用 Go 1.27.5 或更高版本，准备好 [TuShare Token](https://tushare.pro/document/1?doc_id=39)。

```bash
go get github.com/open-quant-cn/go-tushare/tushare
export TUSHARE_TOKEN="your_token"
```

在程序中导入 `github.com/open-quant-cn/go-tushare/tushare`，从环境变量读取 Token。请勿把 Token 提交到代码仓库。

```go
api, err := tushare.New(tushare.ClientConfig{Token: os.Getenv("TUSHARE_TOKEN")})
if err != nil {
	log.Fatal(err)
}
defer api.Close()

ctx := context.Background()
```

下面的查询片段分别使用上面的 `api` 和 `ctx`。完整程序见[快速开始](../README.md#快速开始)。

## 查询数据

### 获取历史行情

查询平安银行的[不复权日线](https://tushare.pro/document/2?doc_id=27)。日期格式为 `YYYYMMDD`，停牌日没有行情记录。

```go
bars, err := api.Stock.DailyBar(ctx, &tushare.StockDailyBarParams{
	TSCode:    "000001.SZ",
	StartDate: "20250101",
	EndDate:   "20250110",
})
```

检查 `err` 后遍历 `bars`，通过 `bar.TradeDate`、`bar.Close` 和 `bar.Vol` 读取交易日期、收盘价和成交量。

### 获取股票列表

[股票列表](https://tushare.pro/document/2?doc_id=25)需要 2000 积分。默认返回当前上市的股票。

```go
stocks, err := api.Stock.StockBasic(ctx, &tushare.StockBasicParams{})
if err != nil {
	log.Fatal(err)
}
for _, stock := range stocks {
	fmt.Println(stock.TSCode, stock.Name, stock.ListDate)
}
```

### 按条件筛选

下面的示例从两只股票中筛选深交所主板上市、属于深股通标的的股票。

```go
stocks, err := api.Stock.StockBasic(ctx, &tushare.StockBasicParams{
	TSCode:     "000001.SZ,600000.SH",
	Exchange:   tushare.ExchangeSZSE,
	Market:     tushare.StockBasicMarketMain,
	ListStatus: tushare.StockBasicListStatusListed,
	IsHS:       tushare.StockBasicIsHSShenzhen,
})
```

`TSCode` 支持用英文逗号分隔多个代码。未设置的条件不会发送。市场、交易所等参数可以使用包内常量，SDK 会在发送请求前检查枚举值。

### 只取需要的字段

只获取股票代码、名称和上市日期，可以减少传输的数据量。

```go
stocks, err := api.Stock.StockBasic(ctx, &tushare.StockBasicParams{
	Fields: []string{
		tushare.StockBasicFieldTSCode,
		tushare.StockBasicFieldName,
		tushare.StockBasicFieldListDate,
	},
})
```

省略 `Fields` 时，TuShare 返回默认字段。建议使用对应接口的字段常量，未知字段会在本地报错。

## 处理错误

TuShare 返回非零业务码时，SDK 返回 `*tushare.APIError`。例如，Token 无效或积分不足时，可以通过 `Code` 和 `Msg` 查看原因。频率超限会先按重试策略处理。

本地限流错误需用 `errors.Is` 判断。日限额错误也匹配 `resty.ErrRateLimitExceeded`，所以先检查日限额。下面的片段还需导入 `errors` 和 `resty.dev/v3`。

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

## 限流与积分

SDK 默认使用各接口的最低积分档。没有指定分钟频率的接口使用客户端默认值，每分钟 50 次。可用 `WithPoints` 告知 SDK 账号积分，让各接口选择对应档位。

```go
api, err := tushare.New(
	tushare.ClientConfig{Token: os.Getenv("TUSHARE_TOKEN")},
	tushare.WithPoints(8000),
)
```

`WithPoints` 只控制本地限流，实际权限由 TuShare 决定。优先级从高到低依次为单次请求配置、接口积分档位、客户端默认值。

### 每日限额

以下 6 个接口默认有日限额。「兜底」指客户端的分钟频率，「不限」表示 SDK 不启用日计数。

| 接口 | 默认最低档（每分钟 / 每天） | 更高档 |
| --- | --- | --- |
| `report_rc` | 兜底 / 10 | 8000 → 兜底 / 100000，10000 → 兜底 / 不限 |
| `cyq_perf` | 兜底 / 20000 | 10000 → 兜底 / 200000，15000 → 兜底 / 不限 |
| `cyq_chips` | 200 / 20000 | 10000 → 200 / 200000，15000 → 200 / 不限 |
| `limit_list_d`、`kpl_list` | 200 / 10000 | 8000 → 500 / 不限 |
| `idx_anns` | 50 / 1000 | 固定 |

每日限额的计数口径：

- 只有配置了正数日限额的接口才计数，请求明确关闭日限额时既不检查也不累加。
- 额度用尽立即返回 `tushare.ErrDailyLimitExceeded`，不重试。正在等分钟令牌的请求达到各自的日限额时也会立即结束等待。
- 同一个接口的不同限值共享已用量：先用每天 2 次的配置放行两次，再改成每天 3 次，只能再放行一次。
- 分页的每一页、每次重试都各算一次；被熔断拦下的尝试也可能计入，放行后不退回额度。
- 按北京时间自然日切换，进程内计数；不同 Client 独立，重启清零，不跨进程共享。

### 单独调整每日限额

例如，账号有 8000 积分，但创建客户端时没有设置 `WithPoints`。可以只为这次 `report_rc` 请求将日限额从 10 次调至 100000 次，保留已有的分钟频率。

```go
params := &tushare.StockAnalystEarningsForecastParams{TSCode: "000001.SZ"}
rows, err := api.Stock.AnalystEarningsForecast(ctx, params, &tushare.RequestOption{
	RateLimit: &tushare.RateLimitConfig{RequestsPerDay: 100000},
})
```

## 重试与熔断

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

### 配置客户端

以下配置将默认频率改为每分钟 30 次，失败后最多重试 5 次，等待时间从 2 秒递增，最长 60 秒。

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

如需开启熔断，将以下选项传给 `tushare.New`，对该客户端的所有请求生效。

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

## 单次请求

可以为单次查询指定限流、重试和分页上限。下面将本次查询限制为每分钟 10 次，并关闭重试。

```go
params := &tushare.StockBasicParams{TSCode: "000001.SZ"}
stocks, err := api.Stock.StockBasic(ctx, params, &tushare.RequestOption{
	RateLimit: &tushare.RateLimitConfig{RequestsPerMinute: 10},
	Retry:     tushare.RetryConfig{Disabled: true},
})
```

- `RateLimit` 的正值会分别覆盖分钟或每日限额。传入 `&tushare.RateLimitConfig{}` 可关闭本次请求的两种本地限流。
- `Retry` 可以关闭重试或指定重试策略。
- `MaxPages` 限制分页接口最多获取的页数。达到上限后直接返回已获取的数据，默认值 0 表示不限页数。

传入多个 `*tushare.RequestOption` 时，每个选项字段以最后一次显式设置的值为准。

## 常见问题

**为什么历史日线可以查询，股票列表却提示权限不足？**

不同接口的积分要求不同。历史日线支持 120 积分试用，股票列表需要 2000 积分。可以在[接口清单](api.md)中按名称搜索。

**重启程序会恢复 TuShare 的每日额度吗？**

重启会清空进程内的计数。TuShare 仍按服务端记录判断账号剩余额度。

## 本地开发

```bash
git clone git@github.com:open-quant-cn/go-tushare.git
cd go-tushare
go mod download
go test ./...
```

模块路径是 `github.com/open-quant-cn/go-tushare`，代码在 `tushare` 目录，导入路径是 `github.com/open-quant-cn/go-tushare/tushare`，包名是 `tushare`。

提交信息必须符合 [Conventional Commits](https://www.conventionalcommits.org)，仓库自带 `commit-msg` hook 做校验。clone 之后执行一次下面的命令启用它：

```bash
git config core.hooksPath .githooks
```

## 许可证

### [MIT + No Capture License (`MITNC-1.1`)](../LICENSE)

**`NC` 指 No Capture，与 Creative Commons 的 NonCommercial（非商业性使用）无关。** 只要不属于许可证定义的排除方（Excluded Party），并遵守许可条款，商用、Fork 仓库和转售均无需支付许可费。

本许可证授予与 MIT 类似的权利，允许使用、复制、修改、合并、发表、分发、再许可和销售本项目的代码、研究成果、文章、基准测试、数据集和模型权重等。复制或分发时须保留版权声明、完整许可证、SPDX 标识及相关署名和权利管理信息。

对于利用公开作品训练模型，却对公众施加不对等的研究或访问限制、因而被列为排除方的 AI 实验室，权利人保留所有可保留的权利，包括全部文本与数据挖掘权（欧盟指令 2019/790 第 4 条第 3 款）。排除方的定义和例外详见[许可证第 2 条](../LICENSE)。
