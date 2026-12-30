package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/open-quant-cn/go-tushare/tushare"
)

type payload struct {
	API    string `json:"api_name"`
	Token  string
	Fields string
	Params map[string]any
}

func serve(t *testing.T, reply func(payload) any) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p payload
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			t.Error(err)
			return
		}
		if p.Token != "local-test" {
			t.Error("wrong token")
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(reply(p)); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	t.Setenv("TUSHARE_TOKEN", "local-test")
	t.Setenv("TUSHARE_ENDPOINT", server.URL)
}

func example(name string) []string {
	switch name {
	case "broker_recommend":
		return []string{"--month", "202501"}
	case "dc_index":
		return []string{"--idx-type", "行业板块"}
	case "stock_hsgt":
		return []string{"--type", "HK_SZ"}
	case "stock_basic":
		return []string{"--exchange", "SSE"}
	case "fut_basic":
		return []string{"--exchange", "SHFE"}
	case "index_weight":
		return []string{"--index-code", "000300.SH"}
	case "news":
		return []string{"--src", "sina", "--start-date", "2025-01-01 00:00:00", "--end-date", "2025-01-01 12:00:00"}
	case "cctv_news":
		return []string{"--date", "20250110"}
	case "stk_week_month_adj", "stk_weekly_monthly":
		return []string{"--freq", "week"}
	case "fut_holding", "fut_settle", "opt_daily", "top_list", "top_inst", "ci_index_weight_d":
		return []string{"--trade-date", "20250110"}
	case "rt_min", "rt_min_daily", "rt_etf_min", "rt_etf_min_daily", "rt_idx_min", "rt_idx_min_daily", "rt_fut_min":
		return []string{"--freq", "1MIN", "--ts-code", "000001.SZ"}
	case "stk_mins", "etf_mins", "idx_mins", "sw_mins", "ft_mins", "opt_mins", "hk_mins":
		return []string{"--freq", "1min", "--ts-code", "000001.SZ"}
	case "hk_balancesheet", "hk_cashflow", "hk_fina_indicator", "hk_income", "rt_hk_k":
		return []string{"--ts-code", "00700.HK"}
	case "us_balancesheet", "us_cashflow", "us_fina_indicator", "us_income":
		return []string{"--ts-code", "AAPL"}
	case "fund_div", "fund_nav", "fund_portfolio", "rt_etf_k":
		return []string{"--ts-code", "510300.SH"}
	case "cb_price_chg", "cb_rate", "cb_rating", "cb_share", "rt_cb_k", "top10_cb_holders":
		return []string{"--ts-code", "110001.SH"}
	case "balancesheet", "block_trade", "cashflow", "cyq_chips", "cyq_perf", "daily_basic", "dividend", "express", "factor_value", "fina_audit", "fina_indicator", "fina_mainbz", "forecast", "income", "margin_coll", "moneyflow", "monthly", "rt_k", "share_float", "stk_rewards", "top10_floatholders", "top10_holders", "weekly", "index_daily", "rt_idx_k":
		return []string{"--ts-code", "000001.SZ"}
	}
	return nil
}

// Run the public command path for every documented endpoint, without reading SDK source.
func TestDocumentedQueries(t *testing.T) {
	doc, err := os.ReadFile("../../docs/api.md")
	if err != nil {
		t.Fatal(err)
	}
	entries := regexp.MustCompile("\\| `(\\w+)` \\| \\[`([\\w.]+)`\\]").FindAllStringSubmatch(string(doc), -1)
	root := newCommands(false)
	if len(entries) != 277 || len(root.Commands()) != len(entries) || len(root.Groups()) != 10 {
		t.Fatalf("docs=%d commands=%d groups=%d", len(entries), len(root.Commands()), len(root.Groups()))
	}
	requests := make(chan payload, 1)
	serve(t, func(p payload) any {
		select {
		case requests <- p:
		default:
			t.Error("unexpected extra call")
		}
		cols := strings.Split(p.Fields, ",")
		return map[string]any{"code": 0, "data": map[string]any{"fields": cols, "items": [][]any{make([]any, len(cols))}}}
	})
	var stdout bytes.Buffer
	root.SetOut(&stdout)
	seen := map[string]bool{}
	pages := 0
	for _, entry := range entries {
		name, method := entry[1], entry[2]
		if seen[name] {
			t.Fatal("duplicate", name)
		}
		seen[name] = true
		t.Run(name, func(t *testing.T) {
			cmd, _, err := root.Find([]string{name})
			if err != nil || cmd.Name() != name || cmd.Short != method {
				t.Fatalf("expected %s -> %s, got %s %v", name, method, cmd.Short, err)
			}
			group, fn, _ := strings.Cut(method, ".")
			field, ok := reflect.TypeFor[tushare.APIClient]().FieldByName(group)
			if !ok {
				t.Fatal(group)
			}
			m, ok := reflect.PointerTo(field.Type).MethodByName(fn)
			if !ok {
				t.Fatal(fn)
			}
			params := m.Type.In(2).Elem()
			for i := range params.NumField() {
				key, _, _ := strings.Cut(params.Field(i).Tag.Get("json"), ",")
				if key != "-" && cmd.Flags().Lookup(strings.ReplaceAll(key, "_", "-")) == nil {
					t.Errorf("missing input %s", key)
				}
			}
			stdout.Reset()
			t.Setenv("TUSHARE_TOKEN", "")
			root.SetArgs([]string{name, "--help"})
			if err := root.ExecuteContext(t.Context()); err != nil || !strings.Contains(stdout.String(), method) {
				t.Fatalf("help: %v %s", err, &stdout)
			}
			t.Setenv("TUSHARE_TOKEN", "local-test")
			if err := cmd.Flags().Set("help", "false"); err != nil {
				t.Fatal(err)
			}
			_, fields, ok := strings.Cut(cmd.Long, "Available fields:\n  ")
			if !ok {
				t.Fatal("missing fields")
			}
			fields, _, _ = strings.Cut(fields, "\n")
			stdout.Reset()
			root.SetArgs(append([]string{name, "--fields", fields}, example(name)...))
			if err := root.ExecuteContext(t.Context()); err != nil {
				t.Fatal(err)
			}
			select {
			case p := <-requests:
				if p.API != name || p.Fields != strings.ReplaceAll(fields, ", ", ",") {
					t.Errorf("unexpected request %s fields=%s", p.API, p.Fields)
				}
				_, paged := p.Params["limit"]
				if paged {
					pages++
				}
				if paged != (cmd.Flags().Lookup("max-pages") != nil) {
					t.Error("pagination flag mismatch")
				}
			default:
				t.Fatal("no HTTP request")
			}
			var records []map[string]any
			if err := json.Unmarshal(stdout.Bytes(), &records); err != nil || len(records) != 1 || len(records[0]) != strings.Count(fields, ",")+1 {
				t.Fatalf("unexpected JSON %s (%v)", stdout.String(), err)
			}
		})
	}
	if pages != 14 {
		t.Errorf("expected 14 paginated commands, got %d", pages)
	}
}
