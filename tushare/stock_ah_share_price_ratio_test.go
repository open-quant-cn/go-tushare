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

func TestStockAHSharePriceRatio(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["hk_code","ts_code","trade_date","name","ah_premium"],"items":[["02068.HK","601068.SH","20250812","中铝国际",115.84],["03993.HK","603993.SH","20250812","洛阳钼业",6.8]]}}`))
	})

	items, err := api.AHSharePriceRatio(context.Background(), &StockAHSharePriceRatioParams{
		HKCode: "02068.HK",
		TSCode: "600000.SH",
		Fields: []string{
			StockAHSharePriceRatioFieldHKCode,
			StockAHSharePriceRatioFieldTSCode,
			StockAHSharePriceRatioFieldTradeDate,
			StockAHSharePriceRatioFieldName,
			StockAHSharePriceRatioFieldAHPremium,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "stk_ah_comparison" {
		t.Fatalf("expected api_name %q, got %v", "stk_ah_comparison", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "hk_code,ts_code,trade_date,name,ah_premium" {
		t.Fatalf("expected fields %q, got %v", "hk_code,ts_code,trade_date,name,ah_premium", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["hk_code"]; got != "02068.HK" {
		t.Fatalf("expected hk_code %q, got %v", "02068.HK", got)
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
	if first.HKCode != "02068.HK" {
		t.Errorf("expected hk_code %q, got %q", "02068.HK", first.HKCode)
	}
	if first.TSCode != "601068.SH" {
		t.Errorf("expected ts_code %q, got %q", "601068.SH", first.TSCode)
	}
	if first.TradeDate != "20250812" {
		t.Errorf("expected trade_date %q, got %q", "20250812", first.TradeDate)
	}
	if first.Name != "中铝国际" {
		t.Errorf("expected name %q, got %q", "中铝国际", first.Name)
	}
	if first.AHPremium != 115.84 {
		t.Errorf("expected ah_premium %v, got %v", 115.84, first.AHPremium)
	}

	second := items[1]
	if second.HKCode != "03993.HK" {
		t.Errorf("expected hk_code %q, got %q", "03993.HK", second.HKCode)
	}
	if second.TSCode != "603993.SH" {
		t.Errorf("expected ts_code %q, got %q", "603993.SH", second.TSCode)
	}
	if second.TradeDate != "20250812" {
		t.Errorf("expected trade_date %q, got %q", "20250812", second.TradeDate)
	}
	if second.Name != "洛阳钼业" {
		t.Errorf("expected name %q, got %q", "洛阳钼业", second.Name)
	}
	if second.AHPremium != 6.8 {
		t.Errorf("expected ah_premium %v, got %v", 6.8, second.AHPremium)
	}
}

func TestStockAHSharePriceRatioAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["hk_code","ts_code","trade_date","hk_name","hk_pct_chg","hk_close","name","close","pct_chg","ah_comparison","ah_premium"],"items":[["hk_code","ts_code","trade_date","hk_name",5.5,6.5,"name",8.5,9.5,10.5,11.5]]}}`))
	})

	items, err := api.AHSharePriceRatio(context.Background(), &StockAHSharePriceRatioParams{
		HKCode: "02068.HK",
		TSCode: "600000.SH",
		Fields: StockAHSharePriceRatioFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "hk_code,ts_code,trade_date,hk_name,hk_pct_chg,hk_close,name,close,pct_chg,ah_comparison,ah_premium"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockAHSharePriceRatioItem{
		HKCode:       "hk_code",
		TSCode:       "ts_code",
		TradeDate:    "trade_date",
		HKName:       "hk_name",
		HKPctChg:     5.5,
		HKClose:      6.5,
		Name:         "name",
		Close:        8.5,
		PctChg:       9.5,
		AHComparison: 10.5,
		AHPremium:    11.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockAHSharePriceRatioAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.AHSharePriceRatio(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockAHSharePriceRatioWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.AHSharePriceRatio(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockAHSharePriceRatioAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.AHSharePriceRatio(context.Background(), &StockAHSharePriceRatioParams{
		HKCode:    "02068.HK",
		TSCode:    "600000.SH",
		TradeDate: "20250812",
		StartDate: "20250801",
		EndDate:   "20250812",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"hk_code":    "02068.HK",
		"ts_code":    "600000.SH",
		"trade_date": "20250812",
		"start_date": "20250801",
		"end_date":   "20250812",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockAHSharePriceRatioInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockAHSharePriceRatioParams
	}{
		{"hk_code without suffix", &StockAHSharePriceRatioParams{HKCode: "02068"}},
		{"hk_code with an unknown suffix", &StockAHSharePriceRatioParams{HKCode: "02068.SH"}},
		{"hk_code with six digits", &StockAHSharePriceRatioParams{HKCode: "002068.HK"}},
		{"hk_code with a space", &StockAHSharePriceRatioParams{HKCode: "02068.HK, 03993.HK"}},
		{"ts_code without suffix", &StockAHSharePriceRatioParams{HKCode: "02068.HK", TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockAHSharePriceRatioParams{HKCode: "02068.HK", TSCode: "600000.HK"}},
		{"ts_code with a space", &StockAHSharePriceRatioParams{HKCode: "02068.HK", TSCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &StockAHSharePriceRatioParams{HKCode: "02068.HK", TSCode: "600000.SH", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockAHSharePriceRatioParams{HKCode: "02068.HK", TSCode: "600000.SH", TradeDate: "20180532"}},
		{"start_date with dashes", &StockAHSharePriceRatioParams{HKCode: "02068.HK", TSCode: "600000.SH", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockAHSharePriceRatioParams{HKCode: "02068.HK", TSCode: "600000.SH", StartDate: "20180532"}},
		{"end_date with dashes", &StockAHSharePriceRatioParams{HKCode: "02068.HK", TSCode: "600000.SH", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockAHSharePriceRatioParams{HKCode: "02068.HK", TSCode: "600000.SH", EndDate: "20180532"}},
		{"unknown field", &StockAHSharePriceRatioParams{HKCode: "02068.HK", TSCode: "600000.SH", Fields: []string{StockAHSharePriceRatioFieldHKCode, "gross_margin"}}},
		{"empty field", &StockAHSharePriceRatioParams{HKCode: "02068.HK", TSCode: "600000.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.AHSharePriceRatio(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockAHSharePriceRatioInvalidRequestOption(t *testing.T) {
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

	params := &StockAHSharePriceRatioParams{
		HKCode: "02068.HK",
		TSCode: "600000.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.AHSharePriceRatio(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockAHSharePriceRatioDoesNotPaginate(t *testing.T) {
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

	if _, err := api.AHSharePriceRatio(context.Background(), &StockAHSharePriceRatioParams{
		HKCode: "02068.HK",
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

func TestStockAHSharePriceRatioDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","hk_pct_chg"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.AHSharePriceRatio(context.Background(), &StockAHSharePriceRatioParams{
		HKCode: "02068.HK",
		TSCode: "600000.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockAHSharePriceRatioParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockAHSharePriceRatioParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockAHSharePriceRatioParams{
				HKCode:    "02068.HK",
				TSCode:    "600000.SH",
				TradeDate: "20250812",
				StartDate: "20250801",
				EndDate:   "20250812",
			},
			want: `{"hk_code":"02068.HK","ts_code":"600000.SH","trade_date":"20250812","start_date":"20250801","end_date":"20250812"}`,
		},
		{
			name:   "no parameter",
			params: StockAHSharePriceRatioParams{},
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
