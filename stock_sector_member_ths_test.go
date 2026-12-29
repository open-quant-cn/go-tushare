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

func TestStockSectorMemberTHS(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","con_code","con_name","trade_date"],"items":[["883926.TI","688835.SH","高凯技术","20261217"],["883926.TI","688827.SH","钶锐锶","20261217"]]}}`))
	})

	items, err := api.SectorMemberTHS(context.Background(), &StockSectorMemberTHSParams{
		TradeDate: "20261217",
		Fields: []string{
			StockSectorMemberTHSFieldTSCode,
			StockSectorMemberTHSFieldConCode,
			StockSectorMemberTHSFieldConName,
			StockSectorMemberTHSFieldTradeDate,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "ths_member" {
		t.Fatalf("expected api_name %q, got %v", "ths_member", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,con_code,con_name,trade_date" {
		t.Fatalf("expected fields %q, got %v", "ts_code,con_code,con_name,trade_date", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20261217" {
		t.Fatalf("expected trade_date %q, got %v", "20261217", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "883926.TI" {
		t.Errorf("expected ts_code %q, got %q", "883926.TI", first.TSCode)
	}
	if first.ConCode != "688835.SH" {
		t.Errorf("expected con_code %q, got %q", "688835.SH", first.ConCode)
	}
	if first.ConName != "高凯技术" {
		t.Errorf("expected con_name %q, got %q", "高凯技术", first.ConName)
	}
	if first.TradeDate != "20261217" {
		t.Errorf("expected trade_date %q, got %q", "20261217", first.TradeDate)
	}

	second := items[1]
	if second.TSCode != "883926.TI" {
		t.Errorf("expected ts_code %q, got %q", "883926.TI", second.TSCode)
	}
	if second.ConCode != "688827.SH" {
		t.Errorf("expected con_code %q, got %q", "688827.SH", second.ConCode)
	}
	if second.ConName != "钶锐锶" {
		t.Errorf("expected con_name %q, got %q", "钶锐锶", second.ConName)
	}
	if second.TradeDate != "20261217" {
		t.Errorf("expected trade_date %q, got %q", "20261217", second.TradeDate)
	}
}

func TestStockSectorMemberTHSAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","con_code","con_name","weight","trade_date"],"items":[["ts_code","con_code","con_name",4.5,"trade_date"]]}}`))
	})

	items, err := api.SectorMemberTHS(context.Background(), &StockSectorMemberTHSParams{
		TradeDate: "20261217",
		Fields:    stockSectorMemberTHSFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,con_code,con_name,weight,trade_date"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockSectorMemberTHSItem{
		TSCode:    "ts_code",
		ConCode:   "con_code",
		ConName:   "con_name",
		Weight:    4.5,
		TradeDate: "trade_date",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockSectorMemberTHSAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.SectorMemberTHS(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockSectorMemberTHSWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.SectorMemberTHS(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockSectorMemberTHSAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.SectorMemberTHS(context.Background(), &StockSectorMemberTHSParams{
		TSCode:    "883926.TI",
		ConCode:   "600000.SH",
		TradeDate: "20261217",
		StartDate: "20261216",
		EndDate:   "20261217",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "883926.TI",
		"con_code":   "600000.SH",
		"trade_date": "20261217",
		"start_date": "20261216",
		"end_date":   "20261217",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockSectorMemberTHSInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockSectorMemberTHSParams
	}{
		{"con_code without suffix", &StockSectorMemberTHSParams{TradeDate: "20261217", ConCode: "600000"}},
		{"con_code with an unknown suffix", &StockSectorMemberTHSParams{TradeDate: "20261217", ConCode: "600000.HK"}},
		{"con_code with a space", &StockSectorMemberTHSParams{TradeDate: "20261217", ConCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &StockSectorMemberTHSParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockSectorMemberTHSParams{TradeDate: "20180532"}},
		{"start_date with dashes", &StockSectorMemberTHSParams{TradeDate: "20261217", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockSectorMemberTHSParams{TradeDate: "20261217", StartDate: "20180532"}},
		{"end_date with dashes", &StockSectorMemberTHSParams{TradeDate: "20261217", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockSectorMemberTHSParams{TradeDate: "20261217", EndDate: "20180532"}},
		{"unknown field", &StockSectorMemberTHSParams{TradeDate: "20261217", Fields: []string{StockSectorMemberTHSFieldTSCode, "gross_margin"}}},
		{"empty field", &StockSectorMemberTHSParams{TradeDate: "20261217", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SectorMemberTHS(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSectorMemberTHSInvalidRequestOption(t *testing.T) {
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

	params := &StockSectorMemberTHSParams{
		TradeDate: "20261217",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SectorMemberTHS(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSectorMemberTHSDoesNotPaginate(t *testing.T) {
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

	if _, err := api.SectorMemberTHS(context.Background(), &StockSectorMemberTHSParams{
		TradeDate: "20261217",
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

func TestStockSectorMemberTHSDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","weight"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.SectorMemberTHS(context.Background(), &StockSectorMemberTHSParams{
		TradeDate: "20261217",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockSectorMemberTHSParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockSectorMemberTHSParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockSectorMemberTHSParams{
				TSCode:    "883926.TI",
				ConCode:   "600000.SH",
				TradeDate: "20261217",
				StartDate: "20261216",
				EndDate:   "20261217",
			},
			want: `{"ts_code":"883926.TI","con_code":"600000.SH","trade_date":"20261217","start_date":"20261216","end_date":"20261217"}`,
		},
		{
			name:   "no parameter",
			params: StockSectorMemberTHSParams{},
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
