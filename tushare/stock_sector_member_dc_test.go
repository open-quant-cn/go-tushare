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

func TestStockSectorMemberDC(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","con_code","name"],"items":[["20250102","BK1184.DC","002117.SZ","东港股份"],["20250102","BK1184.DC","603662.SH","柯力传感"]]}}`))
	})

	items, err := api.SectorMemberDC(context.Background(), &StockSectorMemberDCParams{
		TradeDate: "20250102",
		Fields: []string{
			StockSectorMemberDCFieldTradeDate,
			StockSectorMemberDCFieldTSCode,
			StockSectorMemberDCFieldConCode,
			StockSectorMemberDCFieldName,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "dc_member" {
		t.Fatalf("expected api_name %q, got %v", "dc_member", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,con_code,name" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,con_code,name", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20250102" {
		t.Fatalf("expected trade_date %q, got %v", "20250102", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20250102" {
		t.Errorf("expected trade_date %q, got %q", "20250102", first.TradeDate)
	}
	if first.TSCode != "BK1184.DC" {
		t.Errorf("expected ts_code %q, got %q", "BK1184.DC", first.TSCode)
	}
	if first.ConCode != "002117.SZ" {
		t.Errorf("expected con_code %q, got %q", "002117.SZ", first.ConCode)
	}
	if first.Name != "东港股份" {
		t.Errorf("expected name %q, got %q", "东港股份", first.Name)
	}

	second := items[1]
	if second.TradeDate != "20250102" {
		t.Errorf("expected trade_date %q, got %q", "20250102", second.TradeDate)
	}
	if second.TSCode != "BK1184.DC" {
		t.Errorf("expected ts_code %q, got %q", "BK1184.DC", second.TSCode)
	}
	if second.ConCode != "603662.SH" {
		t.Errorf("expected con_code %q, got %q", "603662.SH", second.ConCode)
	}
	if second.Name != "柯力传感" {
		t.Errorf("expected name %q, got %q", "柯力传感", second.Name)
	}
}

func TestStockSectorMemberDCAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","con_code","name"],"items":[["trade_date","ts_code","con_code","name"]]}}`))
	})

	items, err := api.SectorMemberDC(context.Background(), &StockSectorMemberDCParams{
		TradeDate: "20250102",
		Fields:    stockSectorMemberDCFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,ts_code,con_code,name"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockSectorMemberDCItem{
		TradeDate: "trade_date",
		TSCode:    "ts_code",
		ConCode:   "con_code",
		Name:      "name",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockSectorMemberDCAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.SectorMemberDC(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockSectorMemberDCWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.SectorMemberDC(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockSectorMemberDCAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.SectorMemberDC(context.Background(), &StockSectorMemberDCParams{
		TSCode:    "BK1184.DC",
		ConCode:   "600000.SH",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250102",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "BK1184.DC",
		"con_code":   "600000.SH",
		"trade_date": "20250102",
		"start_date": "20250101",
		"end_date":   "20250102",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockSectorMemberDCInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockSectorMemberDCParams
	}{
		{"con_code without suffix", &StockSectorMemberDCParams{TradeDate: "20250102", ConCode: "600000"}},
		{"con_code with an unknown suffix", &StockSectorMemberDCParams{TradeDate: "20250102", ConCode: "600000.HK"}},
		{"con_code with a space", &StockSectorMemberDCParams{TradeDate: "20250102", ConCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &StockSectorMemberDCParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockSectorMemberDCParams{TradeDate: "20180532"}},
		{"start_date with dashes", &StockSectorMemberDCParams{TradeDate: "20250102", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockSectorMemberDCParams{TradeDate: "20250102", StartDate: "20180532"}},
		{"end_date with dashes", &StockSectorMemberDCParams{TradeDate: "20250102", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockSectorMemberDCParams{TradeDate: "20250102", EndDate: "20180532"}},
		{"unknown field", &StockSectorMemberDCParams{TradeDate: "20250102", Fields: []string{StockSectorMemberDCFieldTradeDate, "gross_margin"}}},
		{"empty field", &StockSectorMemberDCParams{TradeDate: "20250102", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SectorMemberDC(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSectorMemberDCInvalidRequestOption(t *testing.T) {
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

	params := &StockSectorMemberDCParams{
		TradeDate: "20250102",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SectorMemberDC(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSectorMemberDCDoesNotPaginate(t *testing.T) {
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

	if _, err := api.SectorMemberDC(context.Background(), &StockSectorMemberDCParams{
		TradeDate: "20250102",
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

func TestStockSectorMemberDCDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date"],"items":[["600000.SH",123]]}}`))
	})

	items, err := api.SectorMemberDC(context.Background(), &StockSectorMemberDCParams{
		TradeDate: "20250102",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockSectorMemberDCParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockSectorMemberDCParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockSectorMemberDCParams{
				TSCode:    "BK1184.DC",
				ConCode:   "600000.SH",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "20250102",
			},
			want: `{"ts_code":"BK1184.DC","con_code":"600000.SH","trade_date":"20250102","start_date":"20250101","end_date":"20250102"}`,
		},
		{
			name:   "no parameter",
			params: StockSectorMemberDCParams{},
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
