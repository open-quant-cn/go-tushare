# 命令行使用指南

[返回首页](../README.md) · [接口清单与积分要求](api.md) · [Go SDK 使用指南](usage.md) · [English](cli_en.md)

## 安装与配置

使用 Go 1.27.5 或更高版本，可在任意目录安装，无需克隆仓库。查看帮助无需 Token。

```bash
go install github.com/open-quant-cn/go-tushare/cmd/tushare@latest
tushare --help
tushare daily --help
```

如果终端提示找不到命令，请将 `go env GOBIN` 输出的目录加入 `PATH`。若输出为空，使用 `$(go env GOPATH)/bin`。

如果已在本地检出包含 CLI 的源码，可在仓库根目录运行 `go install ./cmd/tushare` 安装，或用 `go run ./cmd/tushare daily --help` 直接运行。

查询前，将 `your_token` 替换为自己的 [TuShare Token](https://tushare.pro/document/1?doc_id=39)。

```bash
export TUSHARE_TOKEN="your_token"
```

也可以把 [`.env.example`](../.env.example) 复制为当前工作目录的 `.env`，填入 `TUSHARE_TOKEN`。请勿提交真实凭证。

- `TUSHARE_ENDPOINT` 可选。省略或留空时，SDK 使用 `https://api.tushare.pro`。
- 如果进程环境已设置 `TUSHARE_TOKEN`，程序会忽略整个 `.env`。此时如需自定义地址，也要在进程环境设置。
- 否则只读取当前工作目录的 `.env`。进程环境里的 `TUSHARE_ENDPOINT` 优先于文件。显式设置为空也算已设置。

## 查找接口与参数

[接口清单](api.md) 的「TuShare API」列就是命令名。全部 277 个接口都可以通过 `tushare <接口名> --help` 查看参数和返回字段。实际访问权限取决于账号授权。

参数名中的下划线改为短横线，例如 `ts_code` 写成 `--ts-code`。`--fields` 里的字段名保留下划线，用逗号分隔。下面的命令按日期查询平安银行的收盘价。

```bash
tushare daily --ts-code 000001.SZ --start-date 20250101 --end-date 20250110 \
  --fields trade_date,close
```

省略 `--fields` 时，程序按 SDK 结果结构输出全部列。服务端未返回的数值可能显示为 0，建议明确指定需要的列。

## 在终端浏览

标准输入和标准输出都连接终端，且 `TERM` 不是 `dumb` 时，默认打开交互表格。搜索、排序和翻页只处理已获取的数据，不会再次请求接口。

| 按键 | 操作 |
| --- | --- |
| 方向键 | 移动选中单元格，左右查看宽表 |
| `PgUp` / `PgDn`、`g` / `G` | 翻页、跳到首行或末行 |
| `/` | 输入关键词后按回车筛选，清空后按回车恢复全部行 |
| `s` | 按当前列切换升序和降序 |
| `Enter` / `Esc` | 展开当前行的全部字段、返回表格 |
| `q` | 在表格中退出 |

## 导出与管道

`-o` 是 `--output` 的简写，可选 `table`、`csv`、`json` 和 `tui`。非交互环境默认输出 JSON，显式指定 `-o tui` 会报错。

```bash
tushare daily --ts-code 000001.SZ --trade-date 20250110 --fields ts_code,close -o table
tushare stock_basic --exchange SSE --fields ts_code,name -o csv > stocks.csv
tushare daily --trade-date 20250110 --fields ts_code,close > daily.json
tushare daily --trade-date 20250110 -o json | jq 'length'
```

`table` 打印后退出。CSV 包含表头，按 `--fields` 的顺序排列。JSON 返回对象数组。空结果的 CSV 只有表头，JSON 为 `[]`。最后一条命令需要安装 `jq`。

## 分页与退出码

支持自动分页的接口会在帮助中列出 `--max-pages`。默认值 0 表示取完所有可用页。正数限制请求页数，可能只返回部分结果。例如，只取上交所交易日历的第一页。

```bash
tushare trade_cal --exchange SSE --start-date 20250101 --end-date 20251231 \
  --fields cal_date,is_open --max-pages 1 -o csv > calendar.csv
```

错误写入标准错误流。脚本应检查退出码，写入失败时导出文件可能不完整。

| 退出码 | 含义 |
| --- | --- |
| 0 | 成功，包括帮助和空结果 |
| 1 | SDK 校验或查询失败、渲染或写入失败 |
| 2 | 命令、选项、环境配置或交互条件不符合要求 |
