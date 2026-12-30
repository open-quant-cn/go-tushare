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

func TestIndexMarketDailyTradingSummarySZ(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","count","amount","vol","total_share","total_mv","float_share","float_mv"],"items":[["20200320","ABS",541,504804930.72,4843368,5004918501.0,472061975980.53,5004918501.0,472061975980.53],["20200320","ETF",86,10960679423.49,8003777630,99210471704.0,153213629317.87,99210471704.0,153213629317.87]]}}`))
	})

	items, err := api.MarketDailyTradingSummarySZ(context.Background(), &IndexMarketDailyTradingSummarySZParams{
		TradeDate: "20200320",
		Fields: []string{
			IndexMarketDailyTradingSummarySZFieldTradeDate,
			IndexMarketDailyTradingSummarySZFieldTSCode,
			IndexMarketDailyTradingSummarySZFieldCount,
			IndexMarketDailyTradingSummarySZFieldAmount,
			IndexMarketDailyTradingSummarySZFieldVol,
			IndexMarketDailyTradingSummarySZFieldTotalShare,
			IndexMarketDailyTradingSummarySZFieldTotalMV,
			IndexMarketDailyTradingSummarySZFieldFloatShare,
			IndexMarketDailyTradingSummarySZFieldFloatMV,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "sz_daily_info" {
		t.Fatalf("expected api_name %q, got %v", "sz_daily_info", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,count,amount,vol,total_share,total_mv,float_share,float_mv" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,count,amount,vol,total_share,total_mv,float_share,float_mv", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20200320" {
		t.Fatalf("expected trade_date %q, got %v", "20200320", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20200320" {
		t.Errorf("expected trade_date %q, got %q", "20200320", first.TradeDate)
	}
	if first.TSCode != "ABS" {
		t.Errorf("expected ts_code %q, got %q", "ABS", first.TSCode)
	}
	if first.Count != 541 {
		t.Errorf("expected count %v, got %v", 541, first.Count)
	}
	if first.Amount != 504804930.72 {
		t.Errorf("expected amount %v, got %v", 504804930.72, first.Amount)
	}
	if first.Vol != 4843368 {
		t.Errorf("expected vol %v, got %v", 4843368, first.Vol)
	}
	if first.TotalShare != 5004918501.0 {
		t.Errorf("expected total_share %v, got %v", 5004918501.0, first.TotalShare)
	}
	if first.TotalMV != 472061975980.53 {
		t.Errorf("expected total_mv %v, got %v", 472061975980.53, first.TotalMV)
	}
	if first.FloatShare != 5004918501.0 {
		t.Errorf("expected float_share %v, got %v", 5004918501.0, first.FloatShare)
	}
	if first.FloatMV != 472061975980.53 {
		t.Errorf("expected float_mv %v, got %v", 472061975980.53, first.FloatMV)
	}

	second := items[1]
	if second.TradeDate != "20200320" {
		t.Errorf("expected trade_date %q, got %q", "20200320", second.TradeDate)
	}
	if second.TSCode != "ETF" {
		t.Errorf("expected ts_code %q, got %q", "ETF", second.TSCode)
	}
	if second.Count != 86 {
		t.Errorf("expected count %v, got %v", 86, second.Count)
	}
	if second.Amount != 10960679423.49 {
		t.Errorf("expected amount %v, got %v", 10960679423.49, second.Amount)
	}
	if second.Vol != 8003777630 {
		t.Errorf("expected vol %v, got %v", 8003777630, second.Vol)
	}
	if second.TotalShare != 99210471704.0 {
		t.Errorf("expected total_share %v, got %v", 99210471704.0, second.TotalShare)
	}
	if second.TotalMV != 153213629317.87 {
		t.Errorf("expected total_mv %v, got %v", 153213629317.87, second.TotalMV)
	}
	if second.FloatShare != 99210471704.0 {
		t.Errorf("expected float_share %v, got %v", 99210471704.0, second.FloatShare)
	}
	if second.FloatMV != 153213629317.87 {
		t.Errorf("expected float_mv %v, got %v", 153213629317.87, second.FloatMV)
	}
}

func TestIndexMarketDailyTradingSummarySZAllFields(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","count","amount","vol","total_share","total_mv","float_share","float_mv"],"items":[["trade_date","ts_code",3,4.5,5,6.5,7.5,8.5,9.5]]}}`))
	})

	items, err := api.MarketDailyTradingSummarySZ(context.Background(), &IndexMarketDailyTradingSummarySZParams{
		TradeDate: "20200320",
		Fields:    IndexMarketDailyTradingSummarySZFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,ts_code,count,amount,vol,total_share,total_mv,float_share,float_mv"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &IndexMarketDailyTradingSummarySZItem{
		TradeDate:  "trade_date",
		TSCode:     "ts_code",
		Count:      3,
		Amount:     4.5,
		Vol:        5,
		TotalShare: 6.5,
		TotalMV:    7.5,
		FloatShare: 8.5,
		FloatMV:    9.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestIndexMarketDailyTradingSummarySZAPIError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.MarketDailyTradingSummarySZ(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestIndexMarketDailyTradingSummarySZWithoutData(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.MarketDailyTradingSummarySZ(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestIndexMarketDailyTradingSummarySZAllParams(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.MarketDailyTradingSummarySZ(context.Background(), &IndexMarketDailyTradingSummarySZParams{
		TradeDate: "20200320",
		TSCode:    "股票",
		StartDate: "20200319",
		EndDate:   "20200320",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20200320",
		"ts_code":    "股票",
		"start_date": "20200319",
		"end_date":   "20200320",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestIndexMarketDailyTradingSummarySZInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *IndexMarketDailyTradingSummarySZParams
	}{
		{"trade_date with dashes", &IndexMarketDailyTradingSummarySZParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &IndexMarketDailyTradingSummarySZParams{TradeDate: "20180532"}},
		{"start_date with dashes", &IndexMarketDailyTradingSummarySZParams{TradeDate: "20200320", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &IndexMarketDailyTradingSummarySZParams{TradeDate: "20200320", StartDate: "20180532"}},
		{"end_date with dashes", &IndexMarketDailyTradingSummarySZParams{TradeDate: "20200320", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &IndexMarketDailyTradingSummarySZParams{TradeDate: "20200320", EndDate: "20180532"}},
		{"unknown field", &IndexMarketDailyTradingSummarySZParams{TradeDate: "20200320", Fields: []string{IndexMarketDailyTradingSummarySZFieldTradeDate, "gross_margin"}}},
		{"empty field", &IndexMarketDailyTradingSummarySZParams{TradeDate: "20200320", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.MarketDailyTradingSummarySZ(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexMarketDailyTradingSummarySZInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &IndexMarketDailyTradingSummarySZParams{
		TradeDate: "20200320",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.MarketDailyTradingSummarySZ(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexMarketDailyTradingSummarySZDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.MarketDailyTradingSummarySZ(context.Background(), &IndexMarketDailyTradingSummarySZParams{
		TradeDate: "20200320",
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

func TestIndexMarketDailyTradingSummarySZDecodeError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","count"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.MarketDailyTradingSummarySZ(context.Background(), &IndexMarketDailyTradingSummarySZParams{
		TradeDate: "20200320",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestIndexMarketDailyTradingSummarySZParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params IndexMarketDailyTradingSummarySZParams
		want   string
	}{
		{
			name: "every parameter",
			params: IndexMarketDailyTradingSummarySZParams{
				TradeDate: "20200320",
				TSCode:    "股票",
				StartDate: "20200319",
				EndDate:   "20200320",
			},
			want: `{"trade_date":"20200320","ts_code":"股票","start_date":"20200319","end_date":"20200320"}`,
		},
		{
			name:   "no parameter",
			params: IndexMarketDailyTradingSummarySZParams{},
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
