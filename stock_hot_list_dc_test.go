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

func TestStockHotListDC(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","data_type","ts_code","ts_name","rank"],"items":[["20240415","A股市场","601099.SH","太平洋",1],["20240415","A股市场","601995.SH","中金公司",2]]}}`))
	})

	items, err := api.HotListDC(context.Background(), &StockHotListDCParams{
		TradeDate: "20240415",
		Fields: []string{
			StockHotListDCFieldTradeDate,
			StockHotListDCFieldDataType,
			StockHotListDCFieldTSCode,
			StockHotListDCFieldTSName,
			StockHotListDCFieldRank,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "dc_hot" {
		t.Fatalf("expected api_name %q, got %v", "dc_hot", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,data_type,ts_code,ts_name,rank" {
		t.Fatalf("expected fields %q, got %v", "trade_date,data_type,ts_code,ts_name,rank", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20240415" {
		t.Fatalf("expected trade_date %q, got %v", "20240415", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20240415" {
		t.Errorf("expected trade_date %q, got %q", "20240415", first.TradeDate)
	}
	if first.DataType != "A股市场" {
		t.Errorf("expected data_type %q, got %q", "A股市场", first.DataType)
	}
	if first.TSCode != "601099.SH" {
		t.Errorf("expected ts_code %q, got %q", "601099.SH", first.TSCode)
	}
	if first.TSName != "太平洋" {
		t.Errorf("expected ts_name %q, got %q", "太平洋", first.TSName)
	}
	if first.Rank != 1 {
		t.Errorf("expected rank %v, got %v", 1, first.Rank)
	}

	second := items[1]
	if second.TradeDate != "20240415" {
		t.Errorf("expected trade_date %q, got %q", "20240415", second.TradeDate)
	}
	if second.DataType != "A股市场" {
		t.Errorf("expected data_type %q, got %q", "A股市场", second.DataType)
	}
	if second.TSCode != "601995.SH" {
		t.Errorf("expected ts_code %q, got %q", "601995.SH", second.TSCode)
	}
	if second.TSName != "中金公司" {
		t.Errorf("expected ts_name %q, got %q", "中金公司", second.TSName)
	}
	if second.Rank != 2 {
		t.Errorf("expected rank %v, got %v", 2, second.Rank)
	}
}

func TestStockHotListDCAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","data_type","ts_code","ts_name","rank","pct_change","current_price","rank_time"],"items":[["trade_date","data_type","ts_code","ts_name",5,6.5,7.5,"rank_time"]]}}`))
	})

	items, err := api.HotListDC(context.Background(), &StockHotListDCParams{
		TradeDate: "20240415",
		Fields:    stockHotListDCFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,data_type,ts_code,ts_name,rank,pct_change,current_price,rank_time"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockHotListDCItem{
		TradeDate:    "trade_date",
		DataType:     "data_type",
		TSCode:       "ts_code",
		TSName:       "ts_name",
		Rank:         5,
		PctChange:    6.5,
		CurrentPrice: 7.5,
		RankTime:     "rank_time",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockHotListDCAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.HotListDC(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockHotListDCWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.HotListDC(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockHotListDCAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.HotListDC(context.Background(), &StockHotListDCParams{
		TradeDate: "20240415",
		TSCode:    "601099.SH",
		Market:    StockHotListDCMarketAShare,
		HotType:   StockHotListDCHotTypePopularity,
		IsNew:     StockHotListDCIsNewYes,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20240415",
		"ts_code":    "601099.SH",
		"market":     "A股市场",
		"hot_type":   "人气榜",
		"is_new":     "Y",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockHotListDCInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockHotListDCParams
	}{
		{"trade_date with dashes", &StockHotListDCParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockHotListDCParams{TradeDate: "20180532"}},
		{"unknown market", &StockHotListDCParams{TradeDate: "20240415", Market: "未知"}},
		{"unknown hot_type", &StockHotListDCParams{TradeDate: "20240415", HotType: "未知"}},
		{"unknown is_new", &StockHotListDCParams{TradeDate: "20240415", IsNew: "X"}},
		{"unknown field", &StockHotListDCParams{TradeDate: "20240415", Fields: []string{StockHotListDCFieldTradeDate, "gross_margin"}}},
		{"empty field", &StockHotListDCParams{TradeDate: "20240415", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.HotListDC(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockHotListDCInvalidRequestOption(t *testing.T) {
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

	params := &StockHotListDCParams{
		TradeDate: "20240415",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.HotListDC(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockHotListDCDoesNotPaginate(t *testing.T) {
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

	if _, err := api.HotListDC(context.Background(), &StockHotListDCParams{
		TradeDate: "20240415",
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

func TestStockHotListDCDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","rank"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.HotListDC(context.Background(), &StockHotListDCParams{
		TradeDate: "20240415",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockHotListDCParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockHotListDCParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockHotListDCParams{
				TradeDate: "20240415",
				TSCode:    "601099.SH",
				Market:    StockHotListDCMarketAShare,
				HotType:   StockHotListDCHotTypePopularity,
				IsNew:     StockHotListDCIsNewYes,
			},
			want: `{"trade_date":"20240415","ts_code":"601099.SH","market":"A股市场","hot_type":"人气榜","is_new":"Y"}`,
		},
		{
			name:   "no parameter",
			params: StockHotListDCParams{},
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
