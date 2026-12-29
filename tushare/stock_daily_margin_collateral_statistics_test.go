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

func TestStockDailyMarginCollateralStatistics(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","seq_no","name","guar_ratio"],"items":[["20261116","600000.SH",1,"浦发银行",12.5],["20261116","600000.SH",2,"浦发银行",11.75]]}}`))
	})

	items, err := api.DailyMarginCollateralStatistics(context.Background(), &StockDailyMarginCollateralStatisticsParams{
		TSCode: "600000.SH",
		Fields: []string{
			StockDailyMarginCollateralStatisticsFieldTradeDate,
			StockDailyMarginCollateralStatisticsFieldTSCode,
			StockDailyMarginCollateralStatisticsFieldSeqNo,
			StockDailyMarginCollateralStatisticsFieldName,
			StockDailyMarginCollateralStatisticsFieldGuarRatio,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "margin_coll" {
		t.Fatalf("expected api_name %q, got %v", "margin_coll", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,seq_no,name,guar_ratio" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,seq_no,name,guar_ratio", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "600000.SH" {
		t.Fatalf("expected ts_code %q, got %v", "600000.SH", got)
	}

	if _, ok := params["trade_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20261116" {
		t.Errorf("expected trade_date %q, got %q", "20261116", first.TradeDate)
	}
	if first.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", first.TSCode)
	}
	if first.SeqNo != 1 {
		t.Errorf("expected seq_no %v, got %v", 1, first.SeqNo)
	}
	if first.Name != "浦发银行" {
		t.Errorf("expected name %q, got %q", "浦发银行", first.Name)
	}
	if first.GuarRatio != 12.5 {
		t.Errorf("expected guar_ratio %v, got %v", 12.5, first.GuarRatio)
	}

	second := items[1]
	if second.TradeDate != "20261116" {
		t.Errorf("expected trade_date %q, got %q", "20261116", second.TradeDate)
	}
	if second.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", second.TSCode)
	}
	if second.SeqNo != 2 {
		t.Errorf("expected seq_no %v, got %v", 2, second.SeqNo)
	}
	if second.Name != "浦发银行" {
		t.Errorf("expected name %q, got %q", "浦发银行", second.Name)
	}
	if second.GuarRatio != 11.75 {
		t.Errorf("expected guar_ratio %v, got %v", 11.75, second.GuarRatio)
	}
}

func TestStockDailyMarginCollateralStatisticsAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","seq_no","name","pre_qty","change_qty","qty","guar_mcap","total_mcap","guar_ratio"],"items":[["trade_date","ts_code",3,"name",5.5,6.5,7.5,8.5,9.5,10.5]]}}`))
	})

	items, err := api.DailyMarginCollateralStatistics(context.Background(), &StockDailyMarginCollateralStatisticsParams{
		TSCode: "600000.SH",
		Fields: stockDailyMarginCollateralStatisticsFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,ts_code,seq_no,name,pre_qty,change_qty,qty,guar_mcap,total_mcap,guar_ratio"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockDailyMarginCollateralStatisticsItem{
		TradeDate: "trade_date",
		TSCode:    "ts_code",
		SeqNo:     3,
		Name:      "name",
		PreQty:    5.5,
		ChangeQty: 6.5,
		Qty:       7.5,
		GuarMcap:  8.5,
		TotalMcap: 9.5,
		GuarRatio: 10.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockDailyMarginCollateralStatisticsAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyMarginCollateralStatistics(context.Background(), &StockDailyMarginCollateralStatisticsParams{
		TSCode: "600000.SH",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockDailyMarginCollateralStatisticsWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyMarginCollateralStatistics(context.Background(), &StockDailyMarginCollateralStatisticsParams{
		TSCode: "600000.SH",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockDailyMarginCollateralStatisticsAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyMarginCollateralStatistics(context.Background(), &StockDailyMarginCollateralStatisticsParams{
		TradeDate: "20261116",
		TSCode:    "600000.SH",
		StartDate: "20261101",
		EndDate:   "20261116",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20261116",
		"ts_code":    "600000.SH",
		"start_date": "20261101",
		"end_date":   "20261116",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockDailyMarginCollateralStatisticsInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockDailyMarginCollateralStatisticsParams
	}{
		{"no parameter", nil},
		{"trade_date with dashes", &StockDailyMarginCollateralStatisticsParams{TSCode: "600000.SH", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockDailyMarginCollateralStatisticsParams{TSCode: "600000.SH", TradeDate: "20180532"}},
		{"missing ts_code", &StockDailyMarginCollateralStatisticsParams{}},
		{"ts_code without suffix", &StockDailyMarginCollateralStatisticsParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockDailyMarginCollateralStatisticsParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockDailyMarginCollateralStatisticsParams{TSCode: "600000.SH, 600036.SH"}},
		{"start_date with dashes", &StockDailyMarginCollateralStatisticsParams{TSCode: "600000.SH", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockDailyMarginCollateralStatisticsParams{TSCode: "600000.SH", StartDate: "20180532"}},
		{"end_date with dashes", &StockDailyMarginCollateralStatisticsParams{TSCode: "600000.SH", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockDailyMarginCollateralStatisticsParams{TSCode: "600000.SH", EndDate: "20180532"}},
		{"unknown field", &StockDailyMarginCollateralStatisticsParams{TSCode: "600000.SH", Fields: []string{StockDailyMarginCollateralStatisticsFieldTradeDate, "gross_margin"}}},
		{"empty field", &StockDailyMarginCollateralStatisticsParams{TSCode: "600000.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyMarginCollateralStatistics(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyMarginCollateralStatisticsInvalidRequestOption(t *testing.T) {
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

	params := &StockDailyMarginCollateralStatisticsParams{
		TSCode: "600000.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyMarginCollateralStatistics(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyMarginCollateralStatisticsDoesNotPaginate(t *testing.T) {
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

	if _, err := api.DailyMarginCollateralStatistics(context.Background(), &StockDailyMarginCollateralStatisticsParams{
		TSCode: "600000.SH",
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

func TestStockDailyMarginCollateralStatisticsDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","seq_no"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.DailyMarginCollateralStatistics(context.Background(), &StockDailyMarginCollateralStatisticsParams{
		TSCode: "600000.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockDailyMarginCollateralStatisticsParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockDailyMarginCollateralStatisticsParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockDailyMarginCollateralStatisticsParams{
				TradeDate: "20261116",
				TSCode:    "600000.SH",
				StartDate: "20261101",
				EndDate:   "20261116",
			},
			want: `{"trade_date":"20261116","ts_code":"600000.SH","start_date":"20261101","end_date":"20261116"}`,
		},
		{
			name:   "no parameter",
			params: StockDailyMarginCollateralStatisticsParams{},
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
