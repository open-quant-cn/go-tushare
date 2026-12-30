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

func TestStockSectorMemberTDX(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","con_code","con_name"],"items":[["880728.TDX","20250513","000039.SZ","中集集团"],["880728.TDX","20250513","000088.SZ","盐 田 港"]]}}`))
	})

	items, err := api.SectorMemberTDX(context.Background(), &StockSectorMemberTDXParams{
		TradeDate: "20250513",
		Fields: []string{
			StockSectorMemberTDXFieldTSCode,
			StockSectorMemberTDXFieldTradeDate,
			StockSectorMemberTDXFieldConCode,
			StockSectorMemberTDXFieldConName,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "tdx_member" {
		t.Fatalf("expected api_name %q, got %v", "tdx_member", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,con_code,con_name" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,con_code,con_name", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20250513" {
		t.Fatalf("expected trade_date %q, got %v", "20250513", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "880728.TDX" {
		t.Errorf("expected ts_code %q, got %q", "880728.TDX", first.TSCode)
	}
	if first.TradeDate != "20250513" {
		t.Errorf("expected trade_date %q, got %q", "20250513", first.TradeDate)
	}
	if first.ConCode != "000039.SZ" {
		t.Errorf("expected con_code %q, got %q", "000039.SZ", first.ConCode)
	}
	if first.ConName != "中集集团" {
		t.Errorf("expected con_name %q, got %q", "中集集团", first.ConName)
	}

	second := items[1]
	if second.TSCode != "880728.TDX" {
		t.Errorf("expected ts_code %q, got %q", "880728.TDX", second.TSCode)
	}
	if second.TradeDate != "20250513" {
		t.Errorf("expected trade_date %q, got %q", "20250513", second.TradeDate)
	}
	if second.ConCode != "000088.SZ" {
		t.Errorf("expected con_code %q, got %q", "000088.SZ", second.ConCode)
	}
	if second.ConName != "盐 田 港" {
		t.Errorf("expected con_name %q, got %q", "盐 田 港", second.ConName)
	}
}

func TestStockSectorMemberTDXAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","con_code","con_name"],"items":[["ts_code","trade_date","con_code","con_name"]]}}`))
	})

	items, err := api.SectorMemberTDX(context.Background(), &StockSectorMemberTDXParams{
		TradeDate: "20250513",
		Fields:    StockSectorMemberTDXFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,con_code,con_name"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockSectorMemberTDXItem{
		TSCode:    "ts_code",
		TradeDate: "trade_date",
		ConCode:   "con_code",
		ConName:   "con_name",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockSectorMemberTDXAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.SectorMemberTDX(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockSectorMemberTDXWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.SectorMemberTDX(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockSectorMemberTDXAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.SectorMemberTDX(context.Background(), &StockSectorMemberTDXParams{
		TSCode:    "880728.TDX",
		ConCode:   "600000.SH",
		TradeDate: "20250513",
		StartDate: "20250512",
		EndDate:   "20250513",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "880728.TDX",
		"con_code":   "600000.SH",
		"trade_date": "20250513",
		"start_date": "20250512",
		"end_date":   "20250513",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockSectorMemberTDXInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockSectorMemberTDXParams
	}{
		{"con_code without suffix", &StockSectorMemberTDXParams{TradeDate: "20250513", ConCode: "600000"}},
		{"con_code with an unknown suffix", &StockSectorMemberTDXParams{TradeDate: "20250513", ConCode: "600000.HK"}},
		{"con_code with a space", &StockSectorMemberTDXParams{TradeDate: "20250513", ConCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &StockSectorMemberTDXParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockSectorMemberTDXParams{TradeDate: "20180532"}},
		{"start_date with dashes", &StockSectorMemberTDXParams{TradeDate: "20250513", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockSectorMemberTDXParams{TradeDate: "20250513", StartDate: "20180532"}},
		{"end_date with dashes", &StockSectorMemberTDXParams{TradeDate: "20250513", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockSectorMemberTDXParams{TradeDate: "20250513", EndDate: "20180532"}},
		{"unknown field", &StockSectorMemberTDXParams{TradeDate: "20250513", Fields: []string{StockSectorMemberTDXFieldTSCode, "gross_margin"}}},
		{"empty field", &StockSectorMemberTDXParams{TradeDate: "20250513", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SectorMemberTDX(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSectorMemberTDXInvalidRequestOption(t *testing.T) {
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

	params := &StockSectorMemberTDXParams{
		TradeDate: "20250513",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SectorMemberTDX(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSectorMemberTDXDoesNotPaginate(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["600000.SH"]],"has_more":true}}`))
	})

	if _, err := api.SectorMemberTDX(context.Background(), &StockSectorMemberTDXParams{
		TradeDate: "20250513",
	}, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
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

func TestStockSectorMemberTDXDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date"],"items":[["600000.SH",123]]}}`))
	})

	items, err := api.SectorMemberTDX(context.Background(), &StockSectorMemberTDXParams{
		TradeDate: "20250513",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockSectorMemberTDXParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockSectorMemberTDXParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockSectorMemberTDXParams{
				TSCode:    "880728.TDX",
				ConCode:   "600000.SH",
				TradeDate: "20250513",
				StartDate: "20250512",
				EndDate:   "20250513",
			},
			want: `{"ts_code":"880728.TDX","con_code":"600000.SH","trade_date":"20250513","start_date":"20250512","end_date":"20250513"}`,
		},
		{
			name:   "no parameter",
			params: StockSectorMemberTDXParams{},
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
