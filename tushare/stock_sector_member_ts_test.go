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

func TestStockSectorMemberTS(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","con_code","name","trade_date"],"items":[["801417.TS","002482.SZ","广田集团","20261217"],["801417.TS","002547.SZ","*ST春兴","20261217"]]}}`))
	})

	items, err := api.SectorMemberTS(context.Background(), &StockSectorMemberTSParams{
		TradeDate: "20261217",
		Fields: []string{
			StockSectorMemberTSFieldTSCode,
			StockSectorMemberTSFieldConCode,
			StockSectorMemberTSFieldName,
			StockSectorMemberTSFieldTradeDate,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "ts_member" {
		t.Fatalf("expected api_name %q, got %v", "ts_member", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,con_code,name,trade_date" {
		t.Fatalf("expected fields %q, got %v", "ts_code,con_code,name,trade_date", got)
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
	if first.TSCode != "801417.TS" {
		t.Errorf("expected ts_code %q, got %q", "801417.TS", first.TSCode)
	}
	if first.ConCode != "002482.SZ" {
		t.Errorf("expected con_code %q, got %q", "002482.SZ", first.ConCode)
	}
	if first.Name != "广田集团" {
		t.Errorf("expected name %q, got %q", "广田集团", first.Name)
	}
	if first.TradeDate != "20261217" {
		t.Errorf("expected trade_date %q, got %q", "20261217", first.TradeDate)
	}

	second := items[1]
	if second.TSCode != "801417.TS" {
		t.Errorf("expected ts_code %q, got %q", "801417.TS", second.TSCode)
	}
	if second.ConCode != "002547.SZ" {
		t.Errorf("expected con_code %q, got %q", "002547.SZ", second.ConCode)
	}
	if second.Name != "*ST春兴" {
		t.Errorf("expected name %q, got %q", "*ST春兴", second.Name)
	}
	if second.TradeDate != "20261217" {
		t.Errorf("expected trade_date %q, got %q", "20261217", second.TradeDate)
	}
}

func TestStockSectorMemberTSAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","con_code","name","trade_date"],"items":[["ts_code","con_code","name","trade_date"]]}}`))
	})

	items, err := api.SectorMemberTS(context.Background(), &StockSectorMemberTSParams{
		TradeDate: "20261217",
		Fields:    StockSectorMemberTSFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,con_code,name,trade_date"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockSectorMemberTSItem{
		TSCode:    "ts_code",
		ConCode:   "con_code",
		Name:      "name",
		TradeDate: "trade_date",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockSectorMemberTSAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.SectorMemberTS(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockSectorMemberTSWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.SectorMemberTS(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockSectorMemberTSAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.SectorMemberTS(context.Background(), &StockSectorMemberTSParams{
		TSCode:    "801417.TS",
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
		"ts_code":    "801417.TS",
		"con_code":   "600000.SH",
		"trade_date": "20261217",
		"start_date": "20261216",
		"end_date":   "20261217",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockSectorMemberTSInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockSectorMemberTSParams
	}{
		{"con_code without suffix", &StockSectorMemberTSParams{TradeDate: "20261217", ConCode: "600000"}},
		{"con_code with an unknown suffix", &StockSectorMemberTSParams{TradeDate: "20261217", ConCode: "600000.HK"}},
		{"con_code with a space", &StockSectorMemberTSParams{TradeDate: "20261217", ConCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &StockSectorMemberTSParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockSectorMemberTSParams{TradeDate: "20180532"}},
		{"start_date with dashes", &StockSectorMemberTSParams{TradeDate: "20261217", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockSectorMemberTSParams{TradeDate: "20261217", StartDate: "20180532"}},
		{"end_date with dashes", &StockSectorMemberTSParams{TradeDate: "20261217", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockSectorMemberTSParams{TradeDate: "20261217", EndDate: "20180532"}},
		{"unknown field", &StockSectorMemberTSParams{TradeDate: "20261217", Fields: []string{StockSectorMemberTSFieldTSCode, "gross_margin"}}},
		{"empty field", &StockSectorMemberTSParams{TradeDate: "20261217", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SectorMemberTS(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSectorMemberTSInvalidRequestOption(t *testing.T) {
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

	params := &StockSectorMemberTSParams{
		TradeDate: "20261217",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SectorMemberTS(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSectorMemberTSDoesNotPaginate(t *testing.T) {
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

	if _, err := api.SectorMemberTS(context.Background(), &StockSectorMemberTSParams{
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

func TestStockSectorMemberTSDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","con_code"],"items":[["600000.SH",123]]}}`))
	})

	items, err := api.SectorMemberTS(context.Background(), &StockSectorMemberTSParams{
		TradeDate: "20261217",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockSectorMemberTSParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockSectorMemberTSParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockSectorMemberTSParams{
				TSCode:    "801417.TS",
				ConCode:   "600000.SH",
				TradeDate: "20261217",
				StartDate: "20261216",
				EndDate:   "20261217",
			},
			want: `{"ts_code":"801417.TS","con_code":"600000.SH","trade_date":"20261217","start_date":"20261216","end_date":"20261217"}`,
		},
		{
			name:   "no parameter",
			params: StockSectorMemberTSParams{},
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
