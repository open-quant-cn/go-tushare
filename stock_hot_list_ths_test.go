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

func TestStockHotListTHS(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","data_type","ts_code","ts_name","hot"],"items":[["20240315","热股","300750.SZ","宁德时代",214462],["20240315","热股","603580.SH","艾艾精工",185431]]}}`))
	})

	items, err := api.HotListTHS(context.Background(), &StockHotListTHSParams{
		TradeDate: "20240315",
		Fields: []string{
			StockHotListTHSFieldTradeDate,
			StockHotListTHSFieldDataType,
			StockHotListTHSFieldTSCode,
			StockHotListTHSFieldTSName,
			StockHotListTHSFieldHot,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "ths_hot" {
		t.Fatalf("expected api_name %q, got %v", "ths_hot", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,data_type,ts_code,ts_name,hot" {
		t.Fatalf("expected fields %q, got %v", "trade_date,data_type,ts_code,ts_name,hot", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20240315" {
		t.Fatalf("expected trade_date %q, got %v", "20240315", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20240315" {
		t.Errorf("expected trade_date %q, got %q", "20240315", first.TradeDate)
	}
	if first.DataType != "热股" {
		t.Errorf("expected data_type %q, got %q", "热股", first.DataType)
	}
	if first.TSCode != "300750.SZ" {
		t.Errorf("expected ts_code %q, got %q", "300750.SZ", first.TSCode)
	}
	if first.TSName != "宁德时代" {
		t.Errorf("expected ts_name %q, got %q", "宁德时代", first.TSName)
	}
	if first.Hot != 214462 {
		t.Errorf("expected hot %v, got %v", 214462, first.Hot)
	}

	second := items[1]
	if second.TradeDate != "20240315" {
		t.Errorf("expected trade_date %q, got %q", "20240315", second.TradeDate)
	}
	if second.DataType != "热股" {
		t.Errorf("expected data_type %q, got %q", "热股", second.DataType)
	}
	if second.TSCode != "603580.SH" {
		t.Errorf("expected ts_code %q, got %q", "603580.SH", second.TSCode)
	}
	if second.TSName != "艾艾精工" {
		t.Errorf("expected ts_name %q, got %q", "艾艾精工", second.TSName)
	}
	if second.Hot != 185431 {
		t.Errorf("expected hot %v, got %v", 185431, second.Hot)
	}
}

func TestStockHotListTHSAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","data_type","ts_code","ts_name","rank","pct_change","current_price","concept","rank_reason","hot","rank_time"],"items":[["trade_date","data_type","ts_code","ts_name",5,6.5,7.5,"concept","rank_reason",10.5,"rank_time"]]}}`))
	})

	items, err := api.HotListTHS(context.Background(), &StockHotListTHSParams{
		TradeDate: "20240315",
		Fields:    stockHotListTHSFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,data_type,ts_code,ts_name,rank,pct_change,current_price,concept,rank_reason,hot,rank_time"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockHotListTHSItem{
		TradeDate:    "trade_date",
		DataType:     "data_type",
		TSCode:       "ts_code",
		TSName:       "ts_name",
		Rank:         5,
		PctChange:    6.5,
		CurrentPrice: 7.5,
		Concept:      "concept",
		RankReason:   "rank_reason",
		Hot:          10.5,
		RankTime:     "rank_time",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockHotListTHSAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.HotListTHS(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockHotListTHSWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.HotListTHS(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockHotListTHSAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.HotListTHS(context.Background(), &StockHotListTHSParams{
		TradeDate: "20240315",
		TSCode:    "300750.SZ",
		Market:    StockHotListTHSMarketHotStock,
		IsNew:     StockHotListTHSIsNewYes,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20240315",
		"ts_code":    "300750.SZ",
		"market":     "热股",
		"is_new":     "Y",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockHotListTHSInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockHotListTHSParams
	}{
		{"trade_date with dashes", &StockHotListTHSParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockHotListTHSParams{TradeDate: "20180532"}},
		{"unknown market", &StockHotListTHSParams{TradeDate: "20240315", Market: "未知"}},
		{"unknown is_new", &StockHotListTHSParams{TradeDate: "20240315", IsNew: "X"}},
		{"unknown field", &StockHotListTHSParams{TradeDate: "20240315", Fields: []string{StockHotListTHSFieldTradeDate, "gross_margin"}}},
		{"empty field", &StockHotListTHSParams{TradeDate: "20240315", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.HotListTHS(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockHotListTHSInvalidRequestOption(t *testing.T) {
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

	params := &StockHotListTHSParams{
		TradeDate: "20240315",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.HotListTHS(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockHotListTHSDoesNotPaginate(t *testing.T) {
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

	if _, err := api.HotListTHS(context.Background(), &StockHotListTHSParams{
		TradeDate: "20240315",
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

func TestStockHotListTHSDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","rank"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.HotListTHS(context.Background(), &StockHotListTHSParams{
		TradeDate: "20240315",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockHotListTHSParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockHotListTHSParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockHotListTHSParams{
				TradeDate: "20240315",
				TSCode:    "300750.SZ",
				Market:    StockHotListTHSMarketHotStock,
				IsNew:     StockHotListTHSIsNewYes,
			},
			want: `{"trade_date":"20240315","ts_code":"300750.SZ","market":"热股","is_new":"Y"}`,
		},
		{
			name:   "no parameter",
			params: StockHotListTHSParams{},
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
