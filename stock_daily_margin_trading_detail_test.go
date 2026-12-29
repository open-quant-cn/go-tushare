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

func TestStockDailyMarginTradingDetail(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","name","rzye","rqye"],"items":[["20180802","600000.SH","浦发银行",4430811000,8238210],["20180802","000002.SZ","万科A",2613071000,30772020]]}}`))
	})

	items, err := api.DailyMarginTradingDetail(context.Background(), &StockDailyMarginTradingDetailParams{
		TradeDate: "20180802",
		Fields: []string{
			StockDailyMarginTradingDetailFieldTradeDate,
			StockDailyMarginTradingDetailFieldTSCode,
			StockDailyMarginTradingDetailFieldName,
			StockDailyMarginTradingDetailFieldRzye,
			StockDailyMarginTradingDetailFieldRqye,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "margin_detail" {
		t.Fatalf("expected api_name %q, got %v", "margin_detail", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,name,rzye,rqye" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,name,rzye,rqye", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20180802" {
		t.Fatalf("expected trade_date %q, got %v", "20180802", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20180802" {
		t.Errorf("expected trade_date %q, got %q", "20180802", first.TradeDate)
	}
	if first.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", first.TSCode)
	}
	if first.Name != "浦发银行" {
		t.Errorf("expected name %q, got %q", "浦发银行", first.Name)
	}
	if first.Rzye != 4430811000 {
		t.Errorf("expected rzye %v, got %v", 4430811000, first.Rzye)
	}
	if first.Rqye != 8238210 {
		t.Errorf("expected rqye %v, got %v", 8238210, first.Rqye)
	}

	second := items[1]
	if second.TradeDate != "20180802" {
		t.Errorf("expected trade_date %q, got %q", "20180802", second.TradeDate)
	}
	if second.TSCode != "000002.SZ" {
		t.Errorf("expected ts_code %q, got %q", "000002.SZ", second.TSCode)
	}
	if second.Name != "万科A" {
		t.Errorf("expected name %q, got %q", "万科A", second.Name)
	}
	if second.Rzye != 2613071000 {
		t.Errorf("expected rzye %v, got %v", 2613071000, second.Rzye)
	}
	if second.Rqye != 30772020 {
		t.Errorf("expected rqye %v, got %v", 30772020, second.Rqye)
	}
}

func TestStockDailyMarginTradingDetailAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","name","rzye","rqye","rzmre","rqyl","rzche","rqchl","rqmcl","rzrqye"],"items":[["trade_date","ts_code","name",4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5]]}}`))
	})

	items, err := api.DailyMarginTradingDetail(context.Background(), &StockDailyMarginTradingDetailParams{
		TradeDate: "20180802",
		Fields:    stockDailyMarginTradingDetailFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,ts_code,name,rzye,rqye,rzmre,rqyl,rzche,rqchl,rqmcl,rzrqye"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockDailyMarginTradingDetailItem{
		TradeDate: "trade_date",
		TSCode:    "ts_code",
		Name:      "name",
		Rzye:      4.5,
		Rqye:      5.5,
		Rzmre:     6.5,
		Rqyl:      7.5,
		Rzche:     8.5,
		Rqchl:     9.5,
		Rqmcl:     10.5,
		Rzrqye:    11.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockDailyMarginTradingDetailAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyMarginTradingDetail(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockDailyMarginTradingDetailWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyMarginTradingDetail(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockDailyMarginTradingDetailAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyMarginTradingDetail(context.Background(), &StockDailyMarginTradingDetailParams{
		TradeDate: "20180802",
		TSCode:    "600000.SH",
		StartDate: "20180801",
		EndDate:   "20180802",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20180802",
		"ts_code":    "600000.SH",
		"start_date": "20180801",
		"end_date":   "20180802",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockDailyMarginTradingDetailInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockDailyMarginTradingDetailParams
	}{
		{"trade_date with dashes", &StockDailyMarginTradingDetailParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockDailyMarginTradingDetailParams{TradeDate: "20180532"}},
		{"ts_code without suffix", &StockDailyMarginTradingDetailParams{TradeDate: "20180802", TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockDailyMarginTradingDetailParams{TradeDate: "20180802", TSCode: "600000.HK"}},
		{"ts_code with a space", &StockDailyMarginTradingDetailParams{TradeDate: "20180802", TSCode: "600000.SH, 600036.SH"}},
		{"start_date with dashes", &StockDailyMarginTradingDetailParams{TradeDate: "20180802", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockDailyMarginTradingDetailParams{TradeDate: "20180802", StartDate: "20180532"}},
		{"end_date with dashes", &StockDailyMarginTradingDetailParams{TradeDate: "20180802", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockDailyMarginTradingDetailParams{TradeDate: "20180802", EndDate: "20180532"}},
		{"unknown field", &StockDailyMarginTradingDetailParams{TradeDate: "20180802", Fields: []string{StockDailyMarginTradingDetailFieldTradeDate, "gross_margin"}}},
		{"empty field", &StockDailyMarginTradingDetailParams{TradeDate: "20180802", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyMarginTradingDetail(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyMarginTradingDetailInvalidRequestOption(t *testing.T) {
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

	params := &StockDailyMarginTradingDetailParams{
		TradeDate: "20180802",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyMarginTradingDetail(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyMarginTradingDetailDoesNotPaginate(t *testing.T) {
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

	if _, err := api.DailyMarginTradingDetail(context.Background(), &StockDailyMarginTradingDetailParams{
		TradeDate: "20180802",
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

func TestStockDailyMarginTradingDetailDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","rzye"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.DailyMarginTradingDetail(context.Background(), &StockDailyMarginTradingDetailParams{
		TradeDate: "20180802",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockDailyMarginTradingDetailParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockDailyMarginTradingDetailParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockDailyMarginTradingDetailParams{
				TradeDate: "20180802",
				TSCode:    "600000.SH",
				StartDate: "20180801",
				EndDate:   "20180802",
			},
			want: `{"trade_date":"20180802","ts_code":"600000.SH","start_date":"20180801","end_date":"20180802"}`,
		},
		{
			name:   "no parameter",
			params: StockDailyMarginTradingDetailParams{},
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
