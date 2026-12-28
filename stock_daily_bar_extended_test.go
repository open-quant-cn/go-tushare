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

func TestStockDailyBarExtended(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","name","close","open"],"items":[["20211012","300605.SZ","恒锋信息",14.86,12.65],["20211012","301017.SZ","漱玉平民",25.21,20.82]]}}`))
	})

	items, err := api.DailyBarExtended(context.Background(), &StockDailyBarExtendedParams{
		TradeDate: "20211012",
		Fields: []string{
			StockDailyBarExtendedFieldTradeDate,
			StockDailyBarExtendedFieldTSCode,
			StockDailyBarExtendedFieldName,
			StockDailyBarExtendedFieldClose,
			StockDailyBarExtendedFieldOpen,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "bak_daily" {
		t.Fatalf("expected api_name %q, got %v", "bak_daily", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,name,close,open" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,name,close,open", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20211012" {
		t.Fatalf("expected trade_date %q, got %v", "20211012", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20211012" {
		t.Errorf("expected trade_date %q, got %q", "20211012", first.TradeDate)
	}
	if first.TSCode != "300605.SZ" {
		t.Errorf("expected ts_code %q, got %q", "300605.SZ", first.TSCode)
	}
	if first.Name != "恒锋信息" {
		t.Errorf("expected name %q, got %q", "恒锋信息", first.Name)
	}
	if first.Close != 14.86 {
		t.Errorf("expected close %v, got %v", 14.86, first.Close)
	}
	if first.Open != 12.65 {
		t.Errorf("expected open %v, got %v", 12.65, first.Open)
	}

	second := items[1]
	if second.TSCode != "301017.SZ" {
		t.Errorf("expected ts_code %q, got %q", "301017.SZ", second.TSCode)
	}
	if second.Close != 25.21 {
		t.Errorf("expected close %v, got %v", 25.21, second.Close)
	}
}

func TestStockDailyBarExtendedAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","name","pct_change","close","change","open","high","low","pre_close","vol_ratio","turn_over","swing","vol","amount","selling","buying","total_share","float_share","pe","industry","area","float_mv","total_mv","avg_price","strength","activity","avg_turnover","attack","interval_3","interval_6"],"items":[["300605.SZ","20211012","恒锋信息",17.47,14.86,2.21,12.65,15.2,12.5,12.65,1.23,5.6,21.3,123456,987654,60000,63000,1.2,0.8,35.6,"软件服务","浙江",25.6,38.4,14.5,12.5,88.8,1.5,3.2,15.6,28.9]]}}`))
	})

	items, err := api.DailyBarExtended(context.Background(), &StockDailyBarExtendedParams{
		TSCode: "300605.SZ",
		Fields: stockDailyBarExtendedFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,name,pct_change,close,change,open,high,low,pre_close,vol_ratio,turn_over,swing,vol,amount,selling,buying,total_share,float_share,pe,industry,area,float_mv,total_mv,avg_price,strength,activity,avg_turnover,attack,interval_3,interval_6"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockDailyBarExtendedItem{
		TSCode:      "300605.SZ",
		TradeDate:   "20211012",
		Name:        "恒锋信息",
		PctChange:   17.47,
		Close:       14.86,
		Change:      2.21,
		Open:        12.65,
		High:        15.2,
		Low:         12.5,
		PreClose:    12.65,
		VolRatio:    1.23,
		TurnOver:    5.6,
		Swing:       21.3,
		Vol:         123456,
		Amount:      987654,
		Selling:     60000,
		Buying:      63000,
		TotalShare:  1.2,
		FloatShare:  0.8,
		PE:          35.6,
		Industry:    "软件服务",
		Area:        "浙江",
		FloatMV:     25.6,
		TotalMV:     38.4,
		AvgPrice:    14.5,
		Strength:    12.5,
		Activity:    88.8,
		AvgTurnover: 1.5,
		Attack:      3.2,
		Interval3:   15.6,
		Interval6:   28.9,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockDailyBarExtendedAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyBarExtended(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockDailyBarExtendedWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyBarExtended(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockDailyBarExtendedAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyBarExtended(context.Background(), &StockDailyBarExtendedParams{
		TSCode:    "300605.SZ",
		TradeDate: "20211012",
		StartDate: "20211001",
		EndDate:   "20211012",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}
	delete(params, "limit")
	delete(params, "offset")

	want := map[string]any{
		"ts_code":    "300605.SZ",
		"trade_date": "20211012",
		"start_date": "20211001",
		"end_date":   "20211012",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockDailyBarExtendedInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockDailyBarExtendedParams
	}{
		{"ts_code without suffix", &StockDailyBarExtendedParams{TSCode: "300605"}},
		{"ts_code with an unknown suffix", &StockDailyBarExtendedParams{TSCode: "300605.HK"}},
		{"ts_code with a space", &StockDailyBarExtendedParams{TSCode: "300605.SZ, 301017.SZ"}},
		{"trade_date with dashes", &StockDailyBarExtendedParams{TradeDate: "2021-10-12"}},
		{"trade_date out of the calendar", &StockDailyBarExtendedParams{TradeDate: "20211032"}},
		{"trade_date before the first date", &StockDailyBarExtendedParams{TradeDate: "20161231"}},
		{"start_date with dashes", &StockDailyBarExtendedParams{StartDate: "2021-10-01"}},
		{"start_date out of the calendar", &StockDailyBarExtendedParams{StartDate: "20211032"}},
		{"start_date before the first date", &StockDailyBarExtendedParams{StartDate: "20161231"}},
		{"end_date with dashes", &StockDailyBarExtendedParams{EndDate: "2021-10-12"}},
		{"end_date out of the calendar", &StockDailyBarExtendedParams{EndDate: "20211032"}},
		{"end_date before the first date", &StockDailyBarExtendedParams{EndDate: "20161231"}},
		{"unknown field", &StockDailyBarExtendedParams{Fields: []string{StockDailyBarExtendedFieldClose, "turnover_rate"}}},
		{"empty field", &StockDailyBarExtendedParams{Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyBarExtended(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyBarExtendedMinDate(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyBarExtended(context.Background(), &StockDailyBarExtendedParams{TradeDate: stockDailyBarExtendedMinDate}); err != nil {
		t.Fatalf("expected %s to be accepted, got %v", stockDailyBarExtendedMinDate, err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}
}

func TestStockDailyBarExtendedInvalidRequestOption(t *testing.T) {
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

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyBarExtended(context.Background(), nil, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyBarExtendedPaginates(t *testing.T) {
	var calls atomic.Int32
	var params []map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Params map[string]any `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		params = append(params, body.Params)

		writeTestPage(t, w, stockDailyBarExtendedPageSize, calls.Add(1) == 1)
	})

	items, err := api.DailyBarExtended(context.Background(), nil, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}

	if len(items) != 2*stockDailyBarExtendedPageSize {
		t.Fatalf("expected %d items, got %d", 2*stockDailyBarExtendedPageSize, len(items))
	}

	if got := params[0]["limit"]; got != float64(stockDailyBarExtendedPageSize) {
		t.Errorf("expected limit %d on the first page, got %v", stockDailyBarExtendedPageSize, got)
	}
	if _, ok := params[0]["offset"]; ok {
		t.Errorf("expected no offset on the first page, got %v", params[0]["offset"])
	}
	if got := params[1]["offset"]; got != float64(stockDailyBarExtendedPageSize) {
		t.Errorf("expected offset %d on the second page, got %v", stockDailyBarExtendedPageSize, got)
	}
}

func TestStockDailyBarExtendedStopsOnShortPage(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, stockDailyBarExtendedPageSize-1, true)
	})

	items, err := api.DailyBarExtended(context.Background(), nil, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}

	if len(items) != stockDailyBarExtendedPageSize-1 {
		t.Fatalf("expected %d items, got %d", stockDailyBarExtendedPageSize-1, len(items))
	}
}

func TestStockDailyBarExtendedMaxPages(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, stockDailyBarExtendedPageSize, true)
	})

	items, err := api.DailyBarExtended(context.Background(), nil, &RequestOption{
		RateLimit: &RateLimitConfig{},
		MaxPages:  2,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}

	if len(items) != 2*stockDailyBarExtendedPageSize {
		t.Fatalf("expected %d items, got %d", 2*stockDailyBarExtendedPageSize, len(items))
	}
}

func TestStockDailyBarExtendedDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","close"],"items":[["300605.SZ","14.86"]]}}`))
	})

	items, err := api.DailyBarExtended(context.Background(), nil)
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockDailyBarExtendedParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockDailyBarExtendedParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockDailyBarExtendedParams{
				TSCode:    "300605.SZ",
				TradeDate: "20211012",
				StartDate: "20211001",
				EndDate:   "20211012",
				Fields:    []string{StockDailyBarExtendedFieldClose, StockDailyBarExtendedFieldOpen},
			},
			want: `{"ts_code":"300605.SZ","trade_date":"20211012","start_date":"20211001","end_date":"20211012"}`,
		},
		{
			name:   "no parameter",
			params: StockDailyBarExtendedParams{},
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
