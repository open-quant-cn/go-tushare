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

func TestStockDailyPriceLimitListKPL(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","trade_date","tag","status"],"items":[["000762.SZ","西藏矿业","20240927","涨停","首板"],["300399.SZ","天利科技","20240927","涨停","首板"]]}}`))
	})

	items, err := api.DailyPriceLimitListKPL(context.Background(), &StockDailyPriceLimitListKPLParams{
		TradeDate: "20240927",
		Fields: []string{
			StockDailyPriceLimitListKPLFieldTSCode,
			StockDailyPriceLimitListKPLFieldName,
			StockDailyPriceLimitListKPLFieldTradeDate,
			StockDailyPriceLimitListKPLFieldTag,
			StockDailyPriceLimitListKPLFieldStatus,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "kpl_list" {
		t.Fatalf("expected api_name %q, got %v", "kpl_list", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,name,trade_date,tag,status" {
		t.Fatalf("expected fields %q, got %v", "ts_code,name,trade_date,tag,status", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20240927" {
		t.Fatalf("expected trade_date %q, got %v", "20240927", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "000762.SZ" {
		t.Errorf("expected ts_code %q, got %q", "000762.SZ", first.TSCode)
	}
	if first.Name != "西藏矿业" {
		t.Errorf("expected name %q, got %q", "西藏矿业", first.Name)
	}
	if first.TradeDate != "20240927" {
		t.Errorf("expected trade_date %q, got %q", "20240927", first.TradeDate)
	}
	if first.Tag != "涨停" {
		t.Errorf("expected tag %q, got %q", "涨停", first.Tag)
	}
	if first.Status != "首板" {
		t.Errorf("expected status %q, got %q", "首板", first.Status)
	}

	second := items[1]
	if second.TSCode != "300399.SZ" {
		t.Errorf("expected ts_code %q, got %q", "300399.SZ", second.TSCode)
	}
	if second.Name != "天利科技" {
		t.Errorf("expected name %q, got %q", "天利科技", second.Name)
	}
	if second.TradeDate != "20240927" {
		t.Errorf("expected trade_date %q, got %q", "20240927", second.TradeDate)
	}
	if second.Tag != "涨停" {
		t.Errorf("expected tag %q, got %q", "涨停", second.Tag)
	}
	if second.Status != "首板" {
		t.Errorf("expected status %q, got %q", "首板", second.Status)
	}
}

func TestStockDailyPriceLimitListKPLAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","trade_date","lu_time","ld_time","open_time","last_time","lu_desc","tag","theme","net_change","bid_amount","status","bid_change","bid_turnover","lu_bid_vol","pct_chg","bid_pct_chg","rt_pct_chg","limit_order","amount","turnover_rate","free_float","lu_limit_order","insert_time"],"items":[["ts_code","name","trade_date","lu_time","ld_time","open_time","last_time","lu_desc","tag","theme",11.5,12.5,"status",14.5,15.5,16.5,17.5,18.5,19.5,20.5,21.5,22.5,23.5,24.5,"insert_time"]]}}`))
	})

	items, err := api.DailyPriceLimitListKPL(context.Background(), &StockDailyPriceLimitListKPLParams{
		TradeDate: "20240927",
		Fields:    stockDailyPriceLimitListKPLFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,name,trade_date,lu_time,ld_time,open_time,last_time,lu_desc,tag,theme,net_change,bid_amount,status,bid_change,bid_turnover,lu_bid_vol,pct_chg,bid_pct_chg,rt_pct_chg,limit_order,amount,turnover_rate,free_float,lu_limit_order,insert_time"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockDailyPriceLimitListKPLItem{
		TSCode:       "ts_code",
		Name:         "name",
		TradeDate:    "trade_date",
		LuTime:       "lu_time",
		LdTime:       "ld_time",
		OpenTime:     "open_time",
		LastTime:     "last_time",
		LuDesc:       "lu_desc",
		Tag:          "tag",
		Theme:        "theme",
		NetChange:    11.5,
		BidAmount:    12.5,
		Status:       "status",
		BidChange:    14.5,
		BidTurnover:  15.5,
		LuBidVol:     16.5,
		PctChg:       17.5,
		BidPctChg:    18.5,
		RtPctChg:     19.5,
		LimitOrder:   20.5,
		Amount:       21.5,
		TurnoverRate: 22.5,
		FreeFloat:    23.5,
		LuLimitOrder: 24.5,
		InsertTime:   "insert_time",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockDailyPriceLimitListKPLAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyPriceLimitListKPL(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockDailyPriceLimitListKPLWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyPriceLimitListKPL(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockDailyPriceLimitListKPLAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyPriceLimitListKPL(context.Background(), &StockDailyPriceLimitListKPLParams{
		TSCode:    "600000.SH",
		TradeDate: "20240927",
		Tag:       StockDailyPriceLimitListKPLTagLimitUp,
		StartDate: "20240926",
		EndDate:   "20240927",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "600000.SH",
		"trade_date": "20240927",
		"tag":        "涨停",
		"start_date": "20240926",
		"end_date":   "20240927",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockDailyPriceLimitListKPLInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockDailyPriceLimitListKPLParams
	}{
		{"ts_code without suffix", &StockDailyPriceLimitListKPLParams{TradeDate: "20240927", TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockDailyPriceLimitListKPLParams{TradeDate: "20240927", TSCode: "600000.HK"}},
		{"ts_code with a space", &StockDailyPriceLimitListKPLParams{TradeDate: "20240927", TSCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &StockDailyPriceLimitListKPLParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockDailyPriceLimitListKPLParams{TradeDate: "20180532"}},
		{"unknown tag", &StockDailyPriceLimitListKPLParams{TradeDate: "20240927", Tag: "未知"}},
		{"start_date with dashes", &StockDailyPriceLimitListKPLParams{TradeDate: "20240927", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockDailyPriceLimitListKPLParams{TradeDate: "20240927", StartDate: "20180532"}},
		{"end_date with dashes", &StockDailyPriceLimitListKPLParams{TradeDate: "20240927", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockDailyPriceLimitListKPLParams{TradeDate: "20240927", EndDate: "20180532"}},
		{"unknown field", &StockDailyPriceLimitListKPLParams{TradeDate: "20240927", Fields: []string{StockDailyPriceLimitListKPLFieldTSCode, "gross_margin"}}},
		{"empty field", &StockDailyPriceLimitListKPLParams{TradeDate: "20240927", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyPriceLimitListKPL(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyPriceLimitListKPLInvalidRequestOption(t *testing.T) {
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

	params := &StockDailyPriceLimitListKPLParams{
		TradeDate: "20240927",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyPriceLimitListKPL(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyPriceLimitListKPLDoesNotPaginate(t *testing.T) {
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

	if _, err := api.DailyPriceLimitListKPL(context.Background(), &StockDailyPriceLimitListKPLParams{
		TradeDate: "20240927",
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

func TestStockDailyPriceLimitListKPLDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","net_change"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.DailyPriceLimitListKPL(context.Background(), &StockDailyPriceLimitListKPLParams{
		TradeDate: "20240927",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockDailyPriceLimitListKPLParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockDailyPriceLimitListKPLParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockDailyPriceLimitListKPLParams{
				TSCode:    "600000.SH",
				TradeDate: "20240927",
				Tag:       StockDailyPriceLimitListKPLTagLimitUp,
				StartDate: "20240926",
				EndDate:   "20240927",
			},
			want: `{"ts_code":"600000.SH","trade_date":"20240927","tag":"涨停","start_date":"20240926","end_date":"20240927"}`,
		},
		{
			name:   "no parameter",
			params: StockDailyPriceLimitListKPLParams{},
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
