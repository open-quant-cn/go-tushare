package tushare

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"sync/atomic"
	"testing"
)

func TestStockDailyFundamentals(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","close","pe","total_mv"],"items":[["000001.SZ","20180718",8.70,12.34,149381577.6],["000001.SZ","20180717",8.72,12.37,149724132.9]]}}`))
	})

	items, err := api.DailyFundamentals(context.Background(), &StockDailyFundamentalsParams{
		TSCode:    "000001.SZ",
		StartDate: "20180701",
		EndDate:   "20180718",
		Fields: []string{
			StockDailyFundamentalsFieldTSCode,
			StockDailyFundamentalsFieldTradeDate,
			StockDailyFundamentalsFieldClose,
			StockDailyFundamentalsFieldPE,
			StockDailyFundamentalsFieldTotalMV,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "daily_basic" {
		t.Fatalf("expected api_name %q, got %v", "daily_basic", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,close,pe,total_mv" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,close,pe,total_mv", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "000001.SZ" {
		t.Fatalf("expected ts_code %q, got %v", "000001.SZ", got)
	}
	if got := params["start_date"]; got != "20180701" {
		t.Fatalf("expected start_date %q, got %v", "20180701", got)
	}
	if got := params["end_date"]; got != "20180718" {
		t.Fatalf("expected end_date %q, got %v", "20180718", got)
	}
	if _, ok := params["trade_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "000001.SZ" {
		t.Errorf("expected ts_code %q, got %q", "000001.SZ", first.TSCode)
	}
	if first.TradeDate != "20180718" {
		t.Errorf("expected trade_date %q, got %q", "20180718", first.TradeDate)
	}
	if first.Close != 8.70 {
		t.Errorf("expected close %v, got %v", 8.70, first.Close)
	}
	if first.PE != 12.34 {
		t.Errorf("expected pe %v, got %v", 12.34, first.PE)
	}
	if first.TotalMV != 149381577.6 {
		t.Errorf("expected total_mv %v, got %v", 149381577.6, first.TotalMV)
	}

	second := items[1]
	if second.TradeDate != "20180717" {
		t.Errorf("expected trade_date %q, got %q", "20180717", second.TradeDate)
	}
	if second.PE != 12.37 {
		t.Errorf("expected pe %v, got %v", 12.37, second.PE)
	}
}

func TestStockDailyFundamentalsAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","close","turnover_rate","turnover_rate_f","volume_ratio","pe","pe_ttm","pb","ps","ps_ttm","dv_ratio","dv_ttm","total_share","float_share","free_share","total_mv","circ_mv","limit_status"],"items":[["000001.SZ","20180718",8.70,0.85,1.23,1.05,12.34,13.45,1.23,2.34,2.45,3.21,3.32,1717041.14,1691796.51,1091234.56,149381577.6,147186293.4,1]]}}`))
	})

	items, err := api.DailyFundamentals(context.Background(), &StockDailyFundamentalsParams{
		TradeDate: "20180718",
		Fields:    StockDailyFundamentalsFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,close,turnover_rate,turnover_rate_f,volume_ratio,pe,pe_ttm,pb,ps,ps_ttm,dv_ratio,dv_ttm,total_share,float_share,free_share,total_mv,circ_mv,limit_status"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockDailyFundamentalsItem{
		TSCode:        "000001.SZ",
		TradeDate:     "20180718",
		Close:         8.70,
		TurnoverRate:  0.85,
		TurnoverRateF: 1.23,
		VolumeRatio:   1.05,
		PE:            12.34,
		PETTM:         13.45,
		PB:            1.23,
		PS:            2.34,
		PSTTM:         2.45,
		DVRatio:       3.21,
		DVTTM:         3.32,
		TotalShare:    1717041.14,
		FloatShare:    1691796.51,
		FreeShare:     1091234.56,
		TotalMV:       149381577.6,
		CircMV:        147186293.4,
		LimitStatus:   1,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockDailyFundamentalsAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyFundamentals(context.Background(), &StockDailyFundamentalsParams{TSCode: "000001.SZ"})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockDailyFundamentalsWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyFundamentals(context.Background(), &StockDailyFundamentalsParams{TSCode: "000001.SZ"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockDailyFundamentalsAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyFundamentals(context.Background(), &StockDailyFundamentalsParams{
		TSCode:    "000001.SZ",
		TradeDate: "20180718",
		StartDate: "20180701",
		EndDate:   "20180718",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "000001.SZ",
		"trade_date": "20180718",
		"start_date": "20180701",
		"end_date":   "20180718",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockDailyFundamentalsInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockDailyFundamentalsParams
	}{
		{"no ts_code and no trade_date", nil},
		{"only a date range", &StockDailyFundamentalsParams{StartDate: "20180701", EndDate: "20180718"}},
		{"ts_code without suffix", &StockDailyFundamentalsParams{TSCode: "000001"}},
		{"ts_code with an unknown suffix", &StockDailyFundamentalsParams{TSCode: "000001.HK"}},
		{"ts_code with a space", &StockDailyFundamentalsParams{TSCode: "000001.SZ, 600000.SH"}},
		{"trade_date with dashes", &StockDailyFundamentalsParams{TradeDate: "2018-07-18"}},
		{"trade_date out of the calendar", &StockDailyFundamentalsParams{TradeDate: "20180732"}},
		{"start_date with dashes", &StockDailyFundamentalsParams{TSCode: "000001.SZ", StartDate: "2018-07-01"}},
		{"start_date out of the calendar", &StockDailyFundamentalsParams{TSCode: "000001.SZ", StartDate: "20180732"}},
		{"end_date with dashes", &StockDailyFundamentalsParams{TSCode: "000001.SZ", EndDate: "2018-07-18"}},
		{"end_date out of the calendar", &StockDailyFundamentalsParams{TSCode: "000001.SZ", EndDate: "20180732"}},
		{"unknown field", &StockDailyFundamentalsParams{TSCode: "000001.SZ", Fields: []string{StockDailyFundamentalsFieldPE, "industry"}}},
		{"empty field", &StockDailyFundamentalsParams{TSCode: "000001.SZ", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyFundamentals(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyFundamentalsInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name    string
		options *RequestOption
	}{
		{
			name: "exponential backoff without count",
			options: &RequestOption{
				Retry: RetryConfig{ExponentialBackoff: &ExponentialBackoffStrategy{WaitTimeMin: 1, WaitTimeMax: 2}},
			},
		},
		{
			name: "constant delay without count",
			options: &RequestOption{
				Retry: RetryConfig{ConstantDelay: &RetryConstantDelayStrategy{WaitTime: 1}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyFundamentals(context.Background(), &StockDailyFundamentalsParams{TSCode: "000001.SZ"}, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyFundamentalsDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)

		var body struct {
			Params map[string]any `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		params = body.Params

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["000001.SZ"]],"has_more":true}}`))
	})

	if _, err := api.DailyFundamentals(context.Background(), &StockDailyFundamentalsParams{TSCode: "000001.SZ"}, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}
	if _, ok := params["limit"]; ok {
		t.Errorf("expected no limit parameter, got %v", params["limit"])
	}
	if _, ok := params["offset"]; ok {
		t.Errorf("expected no offset parameter, got %v", params["offset"])
	}
}

func TestStockDailyFundamentalsDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","close"],"items":[["000001.SZ","8.70"]]}}`))
	})

	items, err := api.DailyFundamentals(context.Background(), &StockDailyFundamentalsParams{TSCode: "000001.SZ"})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockDailyFundamentalsParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockDailyFundamentalsParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockDailyFundamentalsParams{
				TSCode:    "000001.SZ",
				TradeDate: "20180718",
				StartDate: "20180701",
				EndDate:   "20180718",
				Fields:    []string{StockDailyFundamentalsFieldPE, StockDailyFundamentalsFieldPB},
			},
			want: `{"ts_code":"000001.SZ","trade_date":"20180718","start_date":"20180701","end_date":"20180718"}`,
		},
		{
			name:   "no parameter",
			params: StockDailyFundamentalsParams{},
			want:   `{}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.params)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if string(data) != tt.want {
				t.Fatalf("expected %s, got %s", tt.want, data)
			}
		})
	}
}
