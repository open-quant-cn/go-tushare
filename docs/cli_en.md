# Command-line guide

[Home](../README_EN.md) · [API catalog and points](api_en.md) · [Go SDK guide](usage_en.md) · [简体中文](cli.md)

## Install and configure

With Go 1.27.5 or later, install the CLI from any directory without cloning the repository. You can view help without a token.

```bash
go install github.com/open-quant-cn/go-tushare/cmd/tushare@latest
tushare --help
tushare daily --help
```

If your shell cannot find `tushare`, add the directory printed by `go env GOBIN` to your `PATH`. If the output is empty, use `$(go env GOPATH)/bin`.

If you already have a checkout that includes the CLI, run `go install ./cmd/tushare` from the repository root or try `go run ./cmd/tushare daily --help` without installing.

Before querying, replace `your_token` with your [TuShare token](https://tushare.pro/document/1?doc_id=39).

```bash
export TUSHARE_TOKEN="your_token"
```

You can also copy [`.env.example`](../.env.example) to `.env` in your working directory and set `TUSHARE_TOKEN` there. Keep credentials out of version control.

- `TUSHARE_ENDPOINT` is optional. The SDK uses `https://api.tushare.pro` if you omit it or leave it empty.
- If the process environment defines `TUSHARE_TOKEN`, the CLI ignores the entire `.env` file. Set any custom endpoint in the environment as well.
- Otherwise, the CLI reads only the `.env` in the working directory. An environment value for `TUSHARE_ENDPOINT` takes precedence over the file, even when explicitly empty.

## Find endpoints and parameters

Use the **TuShare API** column in the [API catalog](api_en.md) as the command name. Run `tushare <endpoint> --help` to see parameters and return fields for any of the 277 endpoints. Access depends on your account permissions.

Replace underscores with hyphens in parameter names, so `ts_code` becomes `--ts-code`. Keep underscores in the comma-separated field names passed to `--fields`. This example retrieves daily closing prices for Ping An Bank.

```bash
tushare daily --ts-code 000001.SZ --start-date 20250101 --end-date 20250110 \
  --fields trade_date,close
```

Omitting `--fields` includes every column in the SDK result type. Missing numeric values may appear as zero, so specify the columns you need.

## Browse results in the terminal

The interactive table opens by default when both standard input and standard output are terminals and `TERM` is not `dumb`. Searching, sorting, and paging through results use only the rows already fetched.

| Key | Action |
| --- | --- |
| Arrow keys | Move between cells and scroll across wide tables |
| `PgUp` / `PgDn`, `g` / `G` | Page up or down, jump to the first or last row |
| `/` | Enter a search term and press Enter to filter. Clear the term and press Enter to show all rows |
| `s` | Toggle ascending or descending order for the selected column |
| `Enter` / `Esc` | Show all fields in the selected row or return to the table |
| `q` | Quit from the table |

## Export and pipe results

Use `-o` or `--output` to select `table`, `csv`, `json`, or `tui`. Non-interactive sessions default to JSON and reject `-o tui`.

```bash
tushare daily --ts-code 000001.SZ --trade-date 20250110 --fields ts_code,close -o table
tushare stock_basic --exchange SSE --fields ts_code,name -o csv > stocks.csv
tushare daily --trade-date 20250110 --fields ts_code,close > daily.json
tushare daily --trade-date 20250110 -o json | jq 'length'
```

The `table` format prints once and exits. CSV includes a header and follows the order of `--fields`. JSON returns an array of objects. Empty results produce only the CSV header or an empty JSON array (`[]`). The last example requires `jq`.

## Pagination and exit codes

Endpoints with automatic pagination list `--max-pages` in their help. The default of 0 fetches all available pages. A positive limit may return partial results. This example exports only the first page of the Shanghai Stock Exchange calendar.

```bash
tushare trade_cal --exchange SSE --start-date 20250101 --end-date 20251231 \
  --fields cal_date,is_open --max-pages 1 -o csv > calendar.csv
```

Errors go to standard error. Check the exit code in scripts because a failed write can leave a partial file.

| Exit code | Meaning |
| --- | --- |
| 0 | Success, including help and empty results |
| 1 | SDK validation, query, rendering, or output failure |
| 2 | Invalid command, options, configuration, or terminal conditions |
