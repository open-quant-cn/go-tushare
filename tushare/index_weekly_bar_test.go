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

func TestIndexWeeklyBar(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","close","open","high","low","vol","amount"],"items":[["000001.SH","20190329",3090.758,3058.8016,3093.0329,2987.7717,168835700000.0,1688151000000.0],["000001.SH","20190322",3104.1487,3027.8012,3125.0192,3009.5071,188636300000.0,1861600000000.0]]}}`))
	})

	items, err := api.WeeklyBar(context.Background(), &IndexWeeklyBarParams{
		TSCode: "000001.SH",
		Fields: []string{
			IndexWeeklyBarFieldTSCode,
			IndexWeeklyBarFieldTradeDate,
			IndexWeeklyBarFieldClose,
			IndexWeeklyBarFieldOpen,
			IndexWeeklyBarFieldHigh,
			IndexWeeklyBarFieldLow,
			IndexWeeklyBarFieldVol,
			IndexWeeklyBarFieldAmount,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "index_weekly" {
		t.Fatalf("expected api_name %q, got %v", "index_weekly", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,close,open,high,low,vol,amount" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,close,open,high,low,vol,amount", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "000001.SH" {
		t.Fatalf("expected ts_code %q, got %v", "000001.SH", got)
	}

	if _, ok := params["trade_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "000001.SH" {
		t.Errorf("expected ts_code %q, got %q", "000001.SH", first.TSCode)
	}
	if first.TradeDate != "20190329" {
		t.Errorf("expected trade_date %q, got %q", "20190329", first.TradeDate)
	}
	if first.Close != 3090.758 {
		t.Errorf("expected close %v, got %v", 3090.758, first.Close)
	}
	if first.Open != 3058.8016 {
		t.Errorf("expected open %v, got %v", 3058.8016, first.Open)
	}
	if first.High != 3093.0329 {
		t.Errorf("expected high %v, got %v", 3093.0329, first.High)
	}
	if first.Low != 2987.7717 {
		t.Errorf("expected low %v, got %v", 2987.7717, first.Low)
	}
	if first.Vol != 168835700000.0 {
		t.Errorf("expected vol %v, got %v", 168835700000.0, first.Vol)
	}
	if first.Amount != 1688151000000.0 {
		t.Errorf("expected amount %v, got %v", 1688151000000.0, first.Amount)
	}

	second := items[1]
	if second.TSCode != "000001.SH" {
		t.Errorf("expected ts_code %q, got %q", "000001.SH", second.TSCode)
	}
	if second.TradeDate != "20190322" {
		t.Errorf("expected trade_date %q, got %q", "20190322", second.TradeDate)
	}
	if second.Close != 3104.1487 {
		t.Errorf("expected close %v, got %v", 3104.1487, second.Close)
	}
	if second.Open != 3027.8012 {
		t.Errorf("expected open %v, got %v", 3027.8012, second.Open)
	}
	if second.High != 3125.0192 {
		t.Errorf("expected high %v, got %v", 3125.0192, second.High)
	}
	if second.Low != 3009.5071 {
		t.Errorf("expected low %v, got %v", 3009.5071, second.Low)
	}
	if second.Vol != 188636300000.0 {
		t.Errorf("expected vol %v, got %v", 188636300000.0, second.Vol)
	}
	if second.Amount != 1861600000000.0 {
		t.Errorf("expected amount %v, got %v", 1861600000000.0, second.Amount)
	}
}

func TestIndexWeeklyBarAllFields(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","close","open","high","low","pre_close","change","pct_chg","vol","amount"],"items":[["ts_code","trade_date",3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5]]}}`))
	})

	items, err := api.WeeklyBar(context.Background(), &IndexWeeklyBarParams{
		TSCode: "000001.SH",
		Fields: indexWeeklyBarFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,close,open,high,low,pre_close,change,pct_chg,vol,amount"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &IndexWeeklyBarItem{
		TSCode:    "ts_code",
		TradeDate: "trade_date",
		Close:     3.5,
		Open:      4.5,
		High:      5.5,
		Low:       6.5,
		PreClose:  7.5,
		Change:    8.5,
		PctChg:    9.5,
		Vol:       10.5,
		Amount:    11.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestIndexWeeklyBarAPIError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.WeeklyBar(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestIndexWeeklyBarWithoutData(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.WeeklyBar(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestIndexWeeklyBarAllParams(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.WeeklyBar(context.Background(), &IndexWeeklyBarParams{
		TSCode:    "000001.SH",
		TradeDate: "20190329",
		StartDate: "20180101",
		EndDate:   "20190329",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "000001.SH",
		"trade_date": "20190329",
		"start_date": "20180101",
		"end_date":   "20190329",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestIndexWeeklyBarInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *IndexWeeklyBarParams
	}{
		{"trade_date with dashes", &IndexWeeklyBarParams{TSCode: "000001.SH", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &IndexWeeklyBarParams{TSCode: "000001.SH", TradeDate: "20180532"}},
		{"start_date with dashes", &IndexWeeklyBarParams{TSCode: "000001.SH", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &IndexWeeklyBarParams{TSCode: "000001.SH", StartDate: "20180532"}},
		{"end_date with dashes", &IndexWeeklyBarParams{TSCode: "000001.SH", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &IndexWeeklyBarParams{TSCode: "000001.SH", EndDate: "20180532"}},
		{"unknown field", &IndexWeeklyBarParams{TSCode: "000001.SH", Fields: []string{IndexWeeklyBarFieldTSCode, "gross_margin"}}},
		{"empty field", &IndexWeeklyBarParams{TSCode: "000001.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.WeeklyBar(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexWeeklyBarInvalidRequestOption(t *testing.T) {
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

	params := &IndexWeeklyBarParams{
		TSCode: "000001.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.WeeklyBar(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexWeeklyBarDoesNotPaginate(t *testing.T) {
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

	if _, err := api.WeeklyBar(context.Background(), &IndexWeeklyBarParams{
		TSCode: "000001.SH",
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

func TestIndexWeeklyBarDecodeError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","close"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.WeeklyBar(context.Background(), &IndexWeeklyBarParams{
		TSCode: "000001.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestIndexWeeklyBarParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params IndexWeeklyBarParams
		want   string
	}{
		{
			name: "every parameter",
			params: IndexWeeklyBarParams{
				TSCode:    "000001.SH",
				TradeDate: "20190329",
				StartDate: "20180101",
				EndDate:   "20190329",
			},
			want: `{"ts_code":"000001.SH","trade_date":"20190329","start_date":"20180101","end_date":"20190329"}`,
		},
		{
			name:   "no parameter",
			params: IndexWeeklyBarParams{},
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
