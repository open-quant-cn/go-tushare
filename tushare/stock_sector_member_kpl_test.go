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

func TestStockSectorMemberKPL(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","plate_name","con_code","trade_date"],"items":[["801862.KP","高股息精选","600519.SH","20261225"],["801856.KP","破净股概念","000002.SZ","20261225"]]}}`))
	})

	items, err := api.SectorMemberKPL(context.Background(), &StockSectorMemberKPLParams{
		TradeDate: "20261225",
		Fields: []string{
			StockSectorMemberKPLFieldTSCode,
			StockSectorMemberKPLFieldPlateName,
			StockSectorMemberKPLFieldConCode,
			StockSectorMemberKPLFieldTradeDate,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "kpl_member" {
		t.Fatalf("expected api_name %q, got %v", "kpl_member", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,plate_name,con_code,trade_date" {
		t.Fatalf("expected fields %q, got %v", "ts_code,plate_name,con_code,trade_date", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20261225" {
		t.Fatalf("expected trade_date %q, got %v", "20261225", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "801862.KP" {
		t.Errorf("expected ts_code %q, got %q", "801862.KP", first.TSCode)
	}
	if first.PlateName != "高股息精选" {
		t.Errorf("expected plate_name %q, got %q", "高股息精选", first.PlateName)
	}
	if first.ConCode != "600519.SH" {
		t.Errorf("expected con_code %q, got %q", "600519.SH", first.ConCode)
	}
	if first.TradeDate != "20261225" {
		t.Errorf("expected trade_date %q, got %q", "20261225", first.TradeDate)
	}

	second := items[1]
	if second.TSCode != "801856.KP" {
		t.Errorf("expected ts_code %q, got %q", "801856.KP", second.TSCode)
	}
	if second.PlateName != "破净股概念" {
		t.Errorf("expected plate_name %q, got %q", "破净股概念", second.PlateName)
	}
	if second.ConCode != "000002.SZ" {
		t.Errorf("expected con_code %q, got %q", "000002.SZ", second.ConCode)
	}
	if second.TradeDate != "20261225" {
		t.Errorf("expected trade_date %q, got %q", "20261225", second.TradeDate)
	}
}

func TestStockSectorMemberKPLAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","plate_name","con_code","trade_date"],"items":[["ts_code","plate_name","con_code","trade_date"]]}}`))
	})

	items, err := api.SectorMemberKPL(context.Background(), &StockSectorMemberKPLParams{
		TradeDate: "20261225",
		Fields:    stockSectorMemberKPLFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,plate_name,con_code,trade_date"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockSectorMemberKPLItem{
		TSCode:    "ts_code",
		PlateName: "plate_name",
		ConCode:   "con_code",
		TradeDate: "trade_date",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockSectorMemberKPLAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.SectorMemberKPL(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockSectorMemberKPLWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.SectorMemberKPL(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockSectorMemberKPLAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.SectorMemberKPL(context.Background(), &StockSectorMemberKPLParams{
		TSCode:    "801862.KP",
		ConCode:   "600000.SH",
		TradeDate: "20261225",
		StartDate: "20261224",
		EndDate:   "20261225",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "801862.KP",
		"con_code":   "600000.SH",
		"trade_date": "20261225",
		"start_date": "20261224",
		"end_date":   "20261225",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockSectorMemberKPLInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockSectorMemberKPLParams
	}{
		{"con_code without suffix", &StockSectorMemberKPLParams{TradeDate: "20261225", ConCode: "600000"}},
		{"con_code with an unknown suffix", &StockSectorMemberKPLParams{TradeDate: "20261225", ConCode: "600000.HK"}},
		{"con_code with a space", &StockSectorMemberKPLParams{TradeDate: "20261225", ConCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &StockSectorMemberKPLParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockSectorMemberKPLParams{TradeDate: "20180532"}},
		{"start_date with dashes", &StockSectorMemberKPLParams{TradeDate: "20261225", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockSectorMemberKPLParams{TradeDate: "20261225", StartDate: "20180532"}},
		{"end_date with dashes", &StockSectorMemberKPLParams{TradeDate: "20261225", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockSectorMemberKPLParams{TradeDate: "20261225", EndDate: "20180532"}},
		{"unknown field", &StockSectorMemberKPLParams{TradeDate: "20261225", Fields: []string{StockSectorMemberKPLFieldTSCode, "gross_margin"}}},
		{"empty field", &StockSectorMemberKPLParams{TradeDate: "20261225", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SectorMemberKPL(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSectorMemberKPLInvalidRequestOption(t *testing.T) {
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

	params := &StockSectorMemberKPLParams{
		TradeDate: "20261225",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SectorMemberKPL(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSectorMemberKPLDoesNotPaginate(t *testing.T) {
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

	if _, err := api.SectorMemberKPL(context.Background(), &StockSectorMemberKPLParams{
		TradeDate: "20261225",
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

func TestStockSectorMemberKPLDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","plate_name"],"items":[["600000.SH",123]]}}`))
	})

	items, err := api.SectorMemberKPL(context.Background(), &StockSectorMemberKPLParams{
		TradeDate: "20261225",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockSectorMemberKPLParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockSectorMemberKPLParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockSectorMemberKPLParams{
				TSCode:    "801862.KP",
				ConCode:   "600000.SH",
				TradeDate: "20261225",
				StartDate: "20261224",
				EndDate:   "20261225",
			},
			want: `{"ts_code":"801862.KP","con_code":"600000.SH","trade_date":"20261225","start_date":"20261224","end_date":"20261225"}`,
		},
		{
			name:   "no parameter",
			params: StockSectorMemberKPLParams{},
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
