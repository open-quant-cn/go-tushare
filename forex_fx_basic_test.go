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

func TestFXBasic(t *testing.T) {
	var body map[string]any

	api := newForexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","min_unit","max_unit","pip","pip_cost"],"items":[["AUS200.FXCM","澳大利亚标准普尔200指数",1.0,2000.0,1.0,0.1],["CHN50.FXCM","富时中国A50指数",1.0,100.0,1.0,0.1]]}}`))
	})

	items, err := api.FXBasic(context.Background(), &FXBasicParams{
		Exchange: "FXCM",
		Classify: FXBasicClassifyIndex,
		Fields: []string{
			FXBasicFieldTSCode,
			FXBasicFieldName,
			FXBasicFieldMinUnit,
			FXBasicFieldMaxUnit,
			FXBasicFieldPip,
			FXBasicFieldPipCost,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fx_obasic" {
		t.Fatalf("expected api_name %q, got %v", "fx_obasic", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,name,min_unit,max_unit,pip,pip_cost" {
		t.Fatalf("expected fields %q, got %v", "ts_code,name,min_unit,max_unit,pip,pip_cost", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["exchange"]; got != "FXCM" {
		t.Fatalf("expected exchange %q, got %v", "FXCM", got)
	}

	if got := params["classify"]; got != "INDEX" {
		t.Fatalf("expected classify %q, got %v", "INDEX", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "AUS200.FXCM" {
		t.Errorf("expected ts_code %q, got %q", "AUS200.FXCM", first.TSCode)
	}
	if first.Name != "澳大利亚标准普尔200指数" {
		t.Errorf("expected name %q, got %q", "澳大利亚标准普尔200指数", first.Name)
	}
	if first.MinUnit != 1.0 {
		t.Errorf("expected min_unit %v, got %v", 1.0, first.MinUnit)
	}
	if first.MaxUnit != 2000.0 {
		t.Errorf("expected max_unit %v, got %v", 2000.0, first.MaxUnit)
	}
	if first.Pip != 1.0 {
		t.Errorf("expected pip %v, got %v", 1.0, first.Pip)
	}
	if first.PipCost != 0.1 {
		t.Errorf("expected pip_cost %v, got %v", 0.1, first.PipCost)
	}

	second := items[1]
	if second.TSCode != "CHN50.FXCM" {
		t.Errorf("expected ts_code %q, got %q", "CHN50.FXCM", second.TSCode)
	}
	if second.Name != "富时中国A50指数" {
		t.Errorf("expected name %q, got %q", "富时中国A50指数", second.Name)
	}
	if second.MinUnit != 1.0 {
		t.Errorf("expected min_unit %v, got %v", 1.0, second.MinUnit)
	}
	if second.MaxUnit != 100.0 {
		t.Errorf("expected max_unit %v, got %v", 100.0, second.MaxUnit)
	}
	if second.Pip != 1.0 {
		t.Errorf("expected pip %v, got %v", 1.0, second.Pip)
	}
	if second.PipCost != 0.1 {
		t.Errorf("expected pip_cost %v, got %v", 0.1, second.PipCost)
	}
}

func TestFXBasicAllFields(t *testing.T) {
	var body map[string]any

	api := newForexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","classify","exchange","min_unit","max_unit","pip","pip_cost","traget_spread","min_stop_distance","trading_hours","break_time"],"items":[["ts_code","name","classify","exchange",5.5,6.5,7.5,8.5,9.5,10.5,"trading_hours","break_time"]]}}`))
	})

	items, err := api.FXBasic(context.Background(), &FXBasicParams{
		Exchange: "FXCM",
		Classify: FXBasicClassifyIndex,
		Fields:   fxBasicFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,name,classify,exchange,min_unit,max_unit,pip,pip_cost,traget_spread,min_stop_distance,trading_hours,break_time"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FXBasicItem{
		TSCode:          "ts_code",
		Name:            "name",
		Classify:        "classify",
		Exchange:        "exchange",
		MinUnit:         5.5,
		MaxUnit:         6.5,
		Pip:             7.5,
		PipCost:         8.5,
		TargetSpread:    9.5,
		MinStopDistance: 10.5,
		TradingHours:    "trading_hours",
		BreakTime:       "break_time",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFXBasicAPIError(t *testing.T) {
	api := newForexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.FXBasic(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFXBasicWithoutData(t *testing.T) {
	api := newForexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FXBasic(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFXBasicAllParams(t *testing.T) {
	var body map[string]any

	api := newForexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.FXBasic(context.Background(), &FXBasicParams{
		Exchange: "FXCM",
		Classify: FXBasicClassifyIndex,
		TSCode:   "AUS200.FXCM",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"exchange": "FXCM",
		"classify": "INDEX",
		"ts_code":  "AUS200.FXCM",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestFXBasicInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newForexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FXBasicParams
	}{
		{"unknown classify", &FXBasicParams{Exchange: "FXCM", Classify: "GOLD"}},
		{"unknown field", &FXBasicParams{Exchange: "FXCM", Classify: FXBasicClassifyIndex, Fields: []string{FXBasicFieldTSCode, "gross_margin"}}},
		{"empty field", &FXBasicParams{Exchange: "FXCM", Classify: FXBasicClassifyIndex, Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FXBasic(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFXBasicInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newForexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &FXBasicParams{
		Exchange: "FXCM",
		Classify: FXBasicClassifyIndex,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FXBasic(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFXBasicDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newForexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.FXBasic(context.Background(), &FXBasicParams{
		Exchange: "FXCM",
		Classify: FXBasicClassifyIndex,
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

func TestFXBasicDecodeError(t *testing.T) {
	api := newForexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","min_unit"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.FXBasic(context.Background(), &FXBasicParams{
		Exchange: "FXCM",
		Classify: FXBasicClassifyIndex,
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFXBasicParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FXBasicParams
		want   string
	}{
		{
			name: "every parameter",
			params: FXBasicParams{
				Exchange: "FXCM",
				Classify: FXBasicClassifyIndex,
				TSCode:   "AUS200.FXCM",
			},
			want: `{"exchange":"FXCM","classify":"INDEX","ts_code":"AUS200.FXCM"}`,
		},
		{
			name:   "no parameter",
			params: FXBasicParams{},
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
