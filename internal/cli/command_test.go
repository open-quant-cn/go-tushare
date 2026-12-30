package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

func invoke(t *testing.T, want int, args ...string) string {
	t.Helper()
	var out, diag bytes.Buffer
	code := execute(t.Context(), args, &out, &diag, false)
	if code != want {
		t.Fatalf("%v: exit %d, want %d: %s", args, code, want, &diag)
	}
	if want == 0 {
		if diag.Len() != 0 {
			t.Fatalf("unexpected error %s", &diag)
		}
		return out.String()
	}
	if out.Len() != 0 || diag.Len() == 0 || strings.Count(diag.String(), "\n") != 1 {
		t.Fatalf("out=%q err=%q", out.String(), diag.String())
	}
	return diag.String()
}

func TestConfigSources(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, k := range []string{"TUSHARE_TOKEN", "TUSHARE_ENDPOINT"} {
		t.Setenv(k, "")
		os.Unsetenv(k)
	}
	write := func(s string) {
		t.Helper()
		if err := os.WriteFile(".env", []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	check := func(token, endpoint string) {
		t.Helper()
		c, err := credentials()
		if err != nil || c.Token != token || c.Endpoint != endpoint {
			t.Errorf("incorrect credentials: %v", err)
		}
	}
	invoke(t, 2, "daily")
	write("TUSHARE_TOKEN=your_token_here")
	invoke(t, 2, "daily")
	write("TUSHARE_TOKEN=file")
	check("file", "")
	write("TUSHARE_TOKEN=file\nTUSHARE_ENDPOINT=")
	check("file", "")
	write("TUSHARE_TOKEN=file\nTUSHARE_ENDPOINT=https://file.invalid")
	check("file", "https://file.invalid")
	if _, ok := os.LookupEnv("TUSHARE_TOKEN"); ok {
		t.Fatal("file value leaked into environment")
	}
	t.Setenv("TUSHARE_ENDPOINT", "https://process.invalid")
	check("file", "https://process.invalid")
	t.Setenv("TUSHARE_ENDPOINT", "")
	check("file", "")
	os.Unsetenv("TUSHARE_ENDPOINT")
	t.Setenv("TUSHARE_TOKEN", "")
	invoke(t, 2, "daily")
	t.Setenv("TUSHARE_TOKEN", "shell")
	check("shell", "")
	write("broken!=private")
	check("shell", "")
	os.Unsetenv("TUSHARE_TOKEN")
	invoke(t, 0, "daily", "--help")
	invoke(t, 0, "--help")
	if strings.Contains(invoke(t, 2, "daily"), "private") {
		t.Fatal("dotenv contents leaked")
	}
	t.Setenv("TUSHARE_TOKEN", "shell")
	t.Setenv("TUSHARE_ENDPOINT", "ftp://private.invalid")
	if strings.Contains(invoke(t, 2, "daily"), "private") {
		t.Fatal("invalid endpoint leaked")
	}
}

func TestRejectBeforeNetwork(t *testing.T) {
	serve(t, func(payload) any { t.Error("unexpected query"); return nil })
	for _, line := range []string{"bad_command", "daily extra", "daily --what", "daily --max-pages 1", "daily --fields=", "daily --fields close,close", "daily --fields unknown", "daily --fields close,", "daily -o tui", "daily --output=", "daily -o xml", "yc_cb --curve-term NaN", "yc_cb --curve-term Inf", "cashflow --is-calc no", "fut_trade_cal --is-open bad"} {
		invoke(t, 2, strings.Fields(line)...)
	}
	invoke(t, 1, "daily", "--trade-date", "invalid")
}

func TestFlagsAndFormats(t *testing.T) {
	captured := make(chan payload, 1)
	serve(t, func(p payload) any {
		captured <- p
		return map[string]any{"data": map[string]any{"fields": []string{"ts_code", "close"}, "items": [][]any{{"000001.SZ", 12.5}}}}
	})
	for _, tc := range []struct {
		args, key string
		value     any
	}{
		{"fut_trade_cal", "is_open", nil},
		{"fut_trade_cal --is-open 0", "is_open", float64(0)},
		{"yc_cb --curve-term 1.5", "curve_term", 1.5},
		{"cashflow --ts-code 000001.SZ --is-calc 1", "is_calc", float64(1)},
		{"stock_basic --exchange SSE", "exchange", "SSE"},
		{"daily --ts-code 000001.SZ,000300.SH", "ts_code", "000001.SZ,000300.SH"},
	} {
		invoke(t, 0, strings.Fields(tc.args)...)
		got, exists := (<-captured).Params[tc.key]
		if got != tc.value || exists != (tc.value != nil) {
			t.Errorf("%s: %v", tc.args, got)
		}
	}
	got := invoke(t, 0, "daily", "--fields", "close, ts_code", "-o", "csv")
	if got != "close,ts_code\n12.5,000001.SZ\n" || (<-captured).Fields != "close,ts_code" {
		t.Fatalf("bad csv %q", got)
	}
	got = invoke(t, 0, "daily", "--fields", "close")
	if !strings.Contains(got, `"close":12.5`) || strings.Contains(got, "ts_code") {
		t.Error(got)
	}
}

func TestPageLimit(t *testing.T) {
	for _, limit := range []string{"1", "0"} {
		t.Run(limit, func(t *testing.T) {
			var calls atomic.Int32
			serve(t, func(p payload) any {
				n := int(p.Params["limit"].(float64))
				first := calls.Add(1) == 1
				if !first && p.Params["offset"] != float64(n) {
					t.Error("incorrect offset")
				}
				if !first {
					n = 1
				}
				return map[string]any{"data": map[string]any{"has_more": first, "items": make([][]any, n)}}
			})
			var records []any
			err := json.Unmarshal([]byte(invoke(t, 0, "stock_company", "--max-pages", limit, "--fields", "ts_code")), &records)
			if err != nil || len(records) != 4500+int(calls.Load())-1 || (limit == "1" && calls.Load() != 1) || (limit == "0" && calls.Load() != 2) {
				t.Fatalf("calls %d rows %d error %v", calls.Load(), len(records), err)
			}
		})
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestFailureHandling(t *testing.T) {
	serve(t, func(p payload) any {
		if p.API == "daily" {
			return map[string]any{"code": -2002, "msg": `denied local-test {"token":"secret"} https://user:secret@example.org/`}
		}
		return map[string]any{"data": nil}
	})
	msg := invoke(t, 1, "daily")
	if !strings.Contains(msg, "denied") || strings.Contains(msg, "local-test") || strings.Contains(msg, "secret") {
		t.Error(msg)
	}
	for _, format := range []string{"csv", "table", "json"} {
		var diag bytes.Buffer
		if code := execute(t.Context(), []string{"stock_basic", "-o", format}, brokenWriter{}, &diag, false); code != 1 || !strings.Contains(diag.String(), "write failed") {
			t.Error(format, code, &diag)
		}
	}
}

func TestFormats(t *testing.T) {
	for _, tty := range []bool{true, false} {
		for _, choice := range []string{"", "json", "csv", "table", "tui"} {
			got, err := resolve(choice, choice != "", tty)
			if choice == "tui" && !tty {
				if err == nil {
					t.Error("expected error")
				}
				continue
			}
			want := choice
			if want == "" {
				want = "json"
				if tty {
					want = "tui"
				}
			}
			if err != nil || got != want {
				t.Errorf("tty=%v mode=%s: %s %v", tty, choice, got, err)
			}
		}
	}
}

func TestTerminalDetection(t *testing.T) {
	for _, tc := range []struct {
		in, out bool
		term    string
		want    bool
	}{
		{true, true, "xterm", true}, {true, true, "dumb", false}, {false, true, "xterm", false}, {true, false, "xterm", false}, {false, false, "", false},
	} {
		if interactive(tc.in, tc.out, tc.term) != tc.want {
			t.Error(tc)
		}
	}
}

func TestCommandName(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"daily", "--help"}} {
		help := invoke(t, 0, args...)
		if !strings.Contains(help, "Usage:\n  tushare ") {
			t.Fatalf("unexpected usage for %v: %s", args, help)
		}
	}
}
