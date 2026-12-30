# go-tushare

可能是北半球最好用的 Tushare Go SDK

简体中文 · [English](README_EN.md) &nbsp; [![codecov](https://codecov.io/gh/open-quant-cn/go-tushare/branch/main/graph/badge.svg)](https://codecov.io/gh/open-quant-cn/go-tushare/branch/main)

**用 Go 获取 [TuShare Pro](https://tushare.pro/) 金融数据。** 从一只股票的收盘价到一只基金的持仓，查询结果都可以直接在 Go 里使用。

[快速开始](#快速开始) · [使用指南](docs/usage.md) · [接口清单与积分要求](docs/api.md)

- **277 个接口**，覆盖股票、基金、指数、期货、期权等 14 类数据。
- **直接读取字段**，用 `bar.Close` 取收盘价、`bar.Vol` 取成交量，无需手动解析 JSON。
- **内置限流和重试**，可按账号积分调整请求频率，遇到临时网络错误自动重试。

## 快速开始

以查询平安银行（`000001.SZ`）的每日收盘价为例。[历史日线](https://tushare.pro/document/2?doc_id=27)支持 **120 积分试用**。

### 命令行

使用 Go 1.27.5 或更高版本，可在任意目录安装。将 `your_token` 换成你的 [TuShare Token](https://tushare.pro/document/1?doc_id=39)。

```bash
go install github.com/open-quant-cn/go-tushare/cmd/tushare@latest
export TUSHARE_TOKEN="your_token"
tushare daily --ts-code 000001.SZ --start-date 20250101 --end-date 20250110 --fields trade_date,close
```

终端中默认打开交互表格，按 `q` 退出。重定向到文件时默认输出 JSON，追加 `-o csv` 可导出 CSV。

[查看命令行指南，包括配置、查询和导出示例 →](docs/cli.md)

### Go SDK

在已有的 Go 模块中安装（需要 Go 1.27.5 或更高版本），然后将 [TuShare Token](https://tushare.pro/document/1?doc_id=39) 填入环境变量。

```bash
go get github.com/open-quant-cn/go-tushare/tushare
export TUSHARE_TOKEN="your_token"
```

将下面的代码保存为 `main.go`，运行 `go run main.go` 即可查看交易日期和收盘价。

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/open-quant-cn/go-tushare/tushare"
)

func main() {
	api, err := tushare.New(tushare.ClientConfig{Token: os.Getenv("TUSHARE_TOKEN")})
	if err != nil {
		log.Fatal(err)
	}
	defer api.Close()

	bars, err := api.Stock.DailyBar(context.Background(), &tushare.StockDailyBarParams{
		TSCode:    "000001.SZ",
		StartDate: "20250101",
		EndDate:   "20250110",
	})
	if err != nil {
		log.Fatal(err)
	}

	for _, bar := range bars {
		fmt.Printf("%s %.2f\n", bar.TradeDate, bar.Close)
	}
}
```

[查看股票筛选、字段选择、错误处理和限流配置 →](docs/usage.md)

## 支持的数据

| 数据分类 | 接口数 | 常用数据 |
| --- | ---: | --- |
| [股票](docs/api.md#股票) | 100 | 日线行情、财务报表、资金流向、龙虎榜 |
| [ETF](docs/api.md#etf) | 17 | 行情、份额、申赎清单 |
| [指数](docs/api.md#指数) | 24 | 行情、成分股权重、行业分类 |
| [公募基金](docs/api.md#公募基金) | 9 | 净值、持仓、分红 |
| [债券](docs/api.md#债券) | 18 | 可转债行情、发行、评级 |
| [外汇](docs/api.md#外汇) | 6 | 人民币中间价、外汇日线、官方储备 |
| [港股](docs/api.md#港股) | 11 | 股票列表、交易日历 |
| [美股](docs/api.md#美股) | 12 | 股票列表、交易日历、ETF 列表 |
| [宏观经济](docs/api.md#宏观经济) | 34 | GDP、CPI、PMI、利率 |
| [大模型语料](docs/api.md#大模型语料) | 12 | 金融科技发展奖获奖项目 |
| [期货](docs/api.md#期货) | 20 | 合约信息、日线行情、仓单日报、结算参数 |
| [现货](docs/api.md#现货) | 2 | 上海黄金基础信息、现货日行情 |
| [期权](docs/api.md#期权) | 10 | 合约信息、日线行情、风险指标、持仓排名 |
| [量化因子](docs/api.md#量化因子) | 2 | 因子列表、因子数据 |
| **[全部接口](docs/api.md)** | **277** | **查看积分要求、TuShare 文档和 Go 方法** |

找不到需要的数据？查看[未列入的接口及原因](docs/api.md#未列入的接口)。

## 参与贡献

[本地开发与提交规范](docs/usage.md#本地开发) · [DeClaude](#no-claude)

### No Claude

本项目默认拒绝由 Claude 生成的提交、拉取请求和议题。

## 许可证

[MIT + No Capture License (`MITNC-1.1`)](LICENSE) · [许可说明与排除条款](docs/usage.md#许可证)
