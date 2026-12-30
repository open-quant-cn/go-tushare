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

func TestHKRealtimeDailyBar(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","pre_close","close","high","open","low","vol","amount"],"items":[["ts_code",1.5,2.5,3.5,4.5,5.5,6.5,7.5]]}}`))
	})

	items, err := api.HKRealtimeDailyBar(context.Background(), &HKRealtimeDailyBarParams{
		TSCode: "00001.HK",
		Fields: []string{
			HKRealtimeDailyBarFieldTSCode,
			HKRealtimeDailyBarFieldPreClose,
			HKRealtimeDailyBarFieldClose,
			HKRealtimeDailyBarFieldHigh,
			HKRealtimeDailyBarFieldOpen,
			HKRealtimeDailyBarFieldLow,
			HKRealtimeDailyBarFieldVol,
			HKRealtimeDailyBarFieldAmount,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "rt_hk_k" {
		t.Fatalf("expected api_name %q, got %v", "rt_hk_k", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,pre_close,close,high,open,low,vol,amount" {
		t.Fatalf("expected fields %q, got %v", "ts_code,pre_close,close,high,open,low,vol,amount", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"ts_code": "00001.HK",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &HKRealtimeDailyBarItem{
		TSCode:   "ts_code",
		PreClose: 1.5,
		Close:    2.5,
		High:     3.5,
		Open:     4.5,
		Low:      5.5,
		Vol:      6.5,
		Amount:   7.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestHKRealtimeDailyBarParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params HKRealtimeDailyBarParams
		want   string
	}{
		{
			name: "every parameter",
			params: HKRealtimeDailyBarParams{
				TSCode: "00001.HK",
			},
			want: `{"ts_code":"00001.HK"}`,
		},
		{
			name:   "no parameter",
			params: HKRealtimeDailyBarParams{},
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

func TestHKRealtimeDailyBarInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *HKRealtimeDailyBarParams
	}{
		{
			name: "missing ts_code",
			params: &HKRealtimeDailyBarParams{
				TSCode: "",
			},
		},
		{
			name: "unknown field",
			params: &HKRealtimeDailyBarParams{
				TSCode: "00001.HK",
				Fields: []string{
					HKRealtimeDailyBarFieldTSCode,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &HKRealtimeDailyBarParams{
				TSCode: "00001.HK",
				Fields: []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.HKRealtimeDailyBar(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestHKRealtimeDailyBarAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.HKRealtimeDailyBar(context.Background(), &HKRealtimeDailyBarParams{
		TSCode: "00001.HK",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestHKRealtimeDailyBarWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.HKRealtimeDailyBar(context.Background(), &HKRealtimeDailyBarParams{
		TSCode: "00001.HK",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestHKRealtimeDailyBarDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","pre_close","close","high","open","low","vol","amount"],"items":[["ts_code","0.5",2.5,3.5,4.5,5.5,6.5,7.5]]}}`))
	})

	items, err := api.HKRealtimeDailyBar(context.Background(), &HKRealtimeDailyBarParams{
		TSCode: "00001.HK",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestHKRealtimeDailyBarDoesNotPaginate(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["ts_code"]],"has_more":true}}`))
	})

	if _, err := api.HKRealtimeDailyBar(context.Background(), &HKRealtimeDailyBarParams{
		TSCode: "00001.HK",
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

func TestHKRealtimeDailyBarInvalidRequestOption(t *testing.T) {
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

	params := &HKRealtimeDailyBarParams{
		TSCode: "00001.HK",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.HKRealtimeDailyBar(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestHKRealtimeDailyBarNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.HKRealtimeDailyBar(context.Background(), nil); err == nil {
		t.Fatal("expected an error")
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}
