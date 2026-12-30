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

func TestFuturesRealtimeMinuteBar(t *testing.T) {
	var body map[string]any

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["code","freq","time","open","close","high","low","vol","amount","oi"],"items":[["code","freq","time",1.5,2.5,3.5,4.5,1,5.5,6.5]]}}`))
	})

	items, err := api.FuturesRealtimeMinuteBar(context.Background(), &FuturesRealtimeMinuteBarParams{
		TSCode: "CU2310.SHF",
		Freq:   RealtimeMinuteBarFreq1Min,
		Fields: []string{
			FuturesRealtimeMinuteBarFieldCode,
			FuturesRealtimeMinuteBarFieldFreq,
			FuturesRealtimeMinuteBarFieldTime,
			FuturesRealtimeMinuteBarFieldOpen,
			FuturesRealtimeMinuteBarFieldClose,
			FuturesRealtimeMinuteBarFieldHigh,
			FuturesRealtimeMinuteBarFieldLow,
			FuturesRealtimeMinuteBarFieldVol,
			FuturesRealtimeMinuteBarFieldAmount,
			FuturesRealtimeMinuteBarFieldOI,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "rt_fut_min" {
		t.Fatalf("expected api_name %q, got %v", "rt_fut_min", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "code,freq,time,open,close,high,low,vol,amount,oi" {
		t.Fatalf("expected fields %q, got %v", "code,freq,time,open,close,high,low,vol,amount,oi", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"ts_code": "CU2310.SHF",
		"freq":    "1MIN",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FuturesRealtimeMinuteBarItem{
		Code:   "code",
		Freq:   "freq",
		Time:   "time",
		Open:   1.5,
		Close:  2.5,
		High:   3.5,
		Low:    4.5,
		Vol:    1,
		Amount: 5.5,
		OI:     6.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFuturesRealtimeMinuteBarParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FuturesRealtimeMinuteBarParams
		want   string
	}{
		{
			name: "every parameter",
			params: FuturesRealtimeMinuteBarParams{
				TSCode: "CU2310.SHF",
				Freq:   RealtimeMinuteBarFreq1Min,
			},
			want: `{"ts_code":"CU2310.SHF","freq":"1MIN"}`,
		},
		{
			name:   "no parameter",
			params: FuturesRealtimeMinuteBarParams{},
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

func TestFuturesRealtimeMinuteBarInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FuturesRealtimeMinuteBarParams
	}{
		{
			name: "missing ts_code",
			params: &FuturesRealtimeMinuteBarParams{
				TSCode: "",
				Freq:   RealtimeMinuteBarFreq1Min,
			},
		},
		{
			name: "missing freq",
			params: &FuturesRealtimeMinuteBarParams{
				TSCode: "CU2310.SHF",
				Freq:   "",
			},
		},
		{
			name: "invalid freq",
			params: &FuturesRealtimeMinuteBarParams{
				TSCode: "CU2310.SHF",
				Freq:   "XXXX",
			},
		},
		{
			name: "unknown field",
			params: &FuturesRealtimeMinuteBarParams{
				TSCode: "CU2310.SHF",
				Freq:   RealtimeMinuteBarFreq1Min,
				Fields: []string{
					FuturesRealtimeMinuteBarFieldCode,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &FuturesRealtimeMinuteBarParams{
				TSCode: "CU2310.SHF",
				Freq:   RealtimeMinuteBarFreq1Min,
				Fields: []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FuturesRealtimeMinuteBar(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFuturesRealtimeMinuteBarAPIError(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.FuturesRealtimeMinuteBar(context.Background(), &FuturesRealtimeMinuteBarParams{
		TSCode: "CU2310.SHF",
		Freq:   RealtimeMinuteBarFreq1Min,
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFuturesRealtimeMinuteBarWithoutData(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FuturesRealtimeMinuteBar(context.Background(), &FuturesRealtimeMinuteBarParams{
		TSCode: "CU2310.SHF",
		Freq:   RealtimeMinuteBarFreq1Min,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFuturesRealtimeMinuteBarDecodeError(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["code","freq","time","open","close","high","low","vol","amount","oi"],"items":[["code","freq","time","0.5",2.5,3.5,4.5,1,5.5,6.5]]}}`))
	})

	items, err := api.FuturesRealtimeMinuteBar(context.Background(), &FuturesRealtimeMinuteBarParams{
		TSCode: "CU2310.SHF",
		Freq:   RealtimeMinuteBarFreq1Min,
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFuturesRealtimeMinuteBarDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)

		var body struct {
			Params map[string]any `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		params = body.Params

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["code"],"items":[["code"]],"has_more":true}}`))
	})

	if _, err := api.FuturesRealtimeMinuteBar(context.Background(), &FuturesRealtimeMinuteBarParams{
		TSCode: "CU2310.SHF",
		Freq:   RealtimeMinuteBarFreq1Min,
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

func TestFuturesRealtimeMinuteBarInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &FuturesRealtimeMinuteBarParams{
		TSCode: "CU2310.SHF",
		Freq:   RealtimeMinuteBarFreq1Min,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FuturesRealtimeMinuteBar(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFuturesRealtimeMinuteBarNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.FuturesRealtimeMinuteBar(context.Background(), nil); err == nil {
		t.Fatal("expected an error")
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}
