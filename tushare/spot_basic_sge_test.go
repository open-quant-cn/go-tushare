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

func TestSpotBasicSGE(t *testing.T) {
	var body map[string]any

	api := newSpotTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ts_name","trade_type","t_unit","p_unit","min_change","price_limit","min_vol","max_vol","trade_mode","margin_rate","liq_rate","trade_time","list_date"],"items":[["ts_code","ts_name","trade_type",1.5,2.5,3.5,4.5,1,2,"trade_mode",5.5,6.5,"trade_time","list_date"]]}}`))
	})

	items, err := api.SpotBasicSGE(context.Background(), &SpotBasicSGEParams{
		TSCode: "Au99.95",
		Fields: []string{
			SpotBasicSGEFieldTSCode,
			SpotBasicSGEFieldTSName,
			SpotBasicSGEFieldTradeType,
			SpotBasicSGEFieldTUnit,
			SpotBasicSGEFieldPUnit,
			SpotBasicSGEFieldMinChange,
			SpotBasicSGEFieldPriceLimit,
			SpotBasicSGEFieldMinVol,
			SpotBasicSGEFieldMaxVol,
			SpotBasicSGEFieldTradeMode,
			SpotBasicSGEFieldMarginRate,
			SpotBasicSGEFieldLiqRate,
			SpotBasicSGEFieldTradeTime,
			SpotBasicSGEFieldListDate,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "sge_basic" {
		t.Fatalf("expected api_name %q, got %v", "sge_basic", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,ts_name,trade_type,t_unit,p_unit,min_change,price_limit,min_vol,max_vol,trade_mode,margin_rate,liq_rate,trade_time,list_date" {
		t.Fatalf("expected fields %q, got %v", "ts_code,ts_name,trade_type,t_unit,p_unit,min_change,price_limit,min_vol,max_vol,trade_mode,margin_rate,liq_rate,trade_time,list_date", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"ts_code": "Au99.95",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &SpotBasicSGEItem{
		TSCode:     "ts_code",
		TSName:     "ts_name",
		TradeType:  "trade_type",
		TUnit:      1.5,
		PUnit:      2.5,
		MinChange:  3.5,
		PriceLimit: 4.5,
		MinVol:     1,
		MaxVol:     2,
		TradeMode:  "trade_mode",
		MarginRate: 5.5,
		LiqRate:    6.5,
		TradeTime:  "trade_time",
		ListDate:   "list_date",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestSpotBasicSGEParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params SpotBasicSGEParams
		want   string
	}{
		{
			name: "every parameter",
			params: SpotBasicSGEParams{
				TSCode: "Au99.95",
			},
			want: `{"ts_code":"Au99.95"}`,
		},
		{
			name:   "no parameter",
			params: SpotBasicSGEParams{},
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

func TestSpotBasicSGEInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newSpotTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *SpotBasicSGEParams
	}{
		{
			name: "unknown field",
			params: &SpotBasicSGEParams{
				TSCode: "Au99.95",
				Fields: []string{
					SpotBasicSGEFieldTSCode,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &SpotBasicSGEParams{
				TSCode: "Au99.95",
				Fields: []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SpotBasicSGE(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestSpotBasicSGEAPIError(t *testing.T) {
	api := newSpotTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.SpotBasicSGE(context.Background(), &SpotBasicSGEParams{
		TSCode: "Au99.95",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestSpotBasicSGEWithoutData(t *testing.T) {
	api := newSpotTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.SpotBasicSGE(context.Background(), &SpotBasicSGEParams{
		TSCode: "Au99.95",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestSpotBasicSGEDecodeError(t *testing.T) {
	api := newSpotTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ts_name","trade_type","t_unit","p_unit","min_change","price_limit","min_vol","max_vol","trade_mode","margin_rate","liq_rate","trade_time","list_date"],"items":[["ts_code","ts_name","trade_type","0.5",2.5,3.5,4.5,1,2,"trade_mode",5.5,6.5,"trade_time","list_date"]]}}`))
	})

	items, err := api.SpotBasicSGE(context.Background(), &SpotBasicSGEParams{
		TSCode: "Au99.95",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestSpotBasicSGEDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newSpotTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.SpotBasicSGE(context.Background(), &SpotBasicSGEParams{
		TSCode: "Au99.95",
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

func TestSpotBasicSGEInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newSpotTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &SpotBasicSGEParams{
		TSCode: "Au99.95",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SpotBasicSGE(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestSpotBasicSGENilParams(t *testing.T) {
	var calls atomic.Int32

	api := newSpotTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.SpotBasicSGE(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}
}
