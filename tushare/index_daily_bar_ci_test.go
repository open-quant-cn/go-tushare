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

func TestIndexDailyBarCI(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","open","low","high","close"],"items":[["CI005001.CI","20230705",2757.5662,2736.8198,2764.1863,2754.2617],["CI005002.CI","20230705",3006.7166,3000.1382,3039.3916,3029.7837]]}}`))
	})

	items, err := api.DailyBarCI(context.Background(), &IndexDailyBarCIParams{
		TradeDate: "20230705",
		Fields: []string{
			IndexDailyBarCIFieldTSCode,
			IndexDailyBarCIFieldTradeDate,
			IndexDailyBarCIFieldOpen,
			IndexDailyBarCIFieldLow,
			IndexDailyBarCIFieldHigh,
			IndexDailyBarCIFieldClose,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "ci_daily" {
		t.Fatalf("expected api_name %q, got %v", "ci_daily", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,open,low,high,close" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,open,low,high,close", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20230705" {
		t.Fatalf("expected trade_date %q, got %v", "20230705", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "CI005001.CI" {
		t.Errorf("expected ts_code %q, got %q", "CI005001.CI", first.TSCode)
	}
	if first.TradeDate != "20230705" {
		t.Errorf("expected trade_date %q, got %q", "20230705", first.TradeDate)
	}
	if first.Open != 2757.5662 {
		t.Errorf("expected open %v, got %v", 2757.5662, first.Open)
	}
	if first.Low != 2736.8198 {
		t.Errorf("expected low %v, got %v", 2736.8198, first.Low)
	}
	if first.High != 2764.1863 {
		t.Errorf("expected high %v, got %v", 2764.1863, first.High)
	}
	if first.Close != 2754.2617 {
		t.Errorf("expected close %v, got %v", 2754.2617, first.Close)
	}

	second := items[1]
	if second.TSCode != "CI005002.CI" {
		t.Errorf("expected ts_code %q, got %q", "CI005002.CI", second.TSCode)
	}
	if second.TradeDate != "20230705" {
		t.Errorf("expected trade_date %q, got %q", "20230705", second.TradeDate)
	}
	if second.Open != 3006.7166 {
		t.Errorf("expected open %v, got %v", 3006.7166, second.Open)
	}
	if second.Low != 3000.1382 {
		t.Errorf("expected low %v, got %v", 3000.1382, second.Low)
	}
	if second.High != 3039.3916 {
		t.Errorf("expected high %v, got %v", 3039.3916, second.High)
	}
	if second.Close != 3029.7837 {
		t.Errorf("expected close %v, got %v", 3029.7837, second.Close)
	}
}

func TestIndexDailyBarCIAllFields(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","open","low","high","close","pre_close","change","pct_change","vol","amount"],"items":[["ts_code","trade_date",3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5]]}}`))
	})

	items, err := api.DailyBarCI(context.Background(), &IndexDailyBarCIParams{
		TradeDate: "20230705",
		Fields:    IndexDailyBarCIFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,open,low,high,close,pre_close,change,pct_change,vol,amount"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &IndexDailyBarCIItem{
		TSCode:    "ts_code",
		TradeDate: "trade_date",
		Open:      3.5,
		Low:       4.5,
		High:      5.5,
		Close:     6.5,
		PreClose:  7.5,
		Change:    8.5,
		PctChange: 9.5,
		Vol:       10.5,
		Amount:    11.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestIndexDailyBarCIAPIError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyBarCI(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestIndexDailyBarCIWithoutData(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyBarCI(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestIndexDailyBarCIAllParams(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyBarCI(context.Background(), &IndexDailyBarCIParams{
		TSCode:    "CI005001.CI",
		TradeDate: "20230705",
		StartDate: "20230701",
		EndDate:   "20230705",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "CI005001.CI",
		"trade_date": "20230705",
		"start_date": "20230701",
		"end_date":   "20230705",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestIndexDailyBarCIInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *IndexDailyBarCIParams
	}{
		{"trade_date with dashes", &IndexDailyBarCIParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &IndexDailyBarCIParams{TradeDate: "20180532"}},
		{"start_date with dashes", &IndexDailyBarCIParams{TradeDate: "20230705", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &IndexDailyBarCIParams{TradeDate: "20230705", StartDate: "20180532"}},
		{"end_date with dashes", &IndexDailyBarCIParams{TradeDate: "20230705", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &IndexDailyBarCIParams{TradeDate: "20230705", EndDate: "20180532"}},
		{"unknown field", &IndexDailyBarCIParams{TradeDate: "20230705", Fields: []string{IndexDailyBarCIFieldTSCode, "gross_margin"}}},
		{"empty field", &IndexDailyBarCIParams{TradeDate: "20230705", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyBarCI(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexDailyBarCIInvalidRequestOption(t *testing.T) {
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

	params := &IndexDailyBarCIParams{
		TradeDate: "20230705",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyBarCI(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexDailyBarCIDoesNotPaginate(t *testing.T) {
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

	if _, err := api.DailyBarCI(context.Background(), &IndexDailyBarCIParams{
		TradeDate: "20230705",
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

func TestIndexDailyBarCIDecodeError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","open"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.DailyBarCI(context.Background(), &IndexDailyBarCIParams{
		TradeDate: "20230705",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestIndexDailyBarCIParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params IndexDailyBarCIParams
		want   string
	}{
		{
			name: "every parameter",
			params: IndexDailyBarCIParams{
				TSCode:    "CI005001.CI",
				TradeDate: "20230705",
				StartDate: "20230701",
				EndDate:   "20230705",
			},
			want: `{"ts_code":"CI005001.CI","trade_date":"20230705","start_date":"20230701","end_date":"20230705"}`,
		},
		{
			name:   "no parameter",
			params: IndexDailyBarCIParams{},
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
