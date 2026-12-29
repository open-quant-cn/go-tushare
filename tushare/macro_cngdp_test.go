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

func TestCNGDP(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["quarter","gdp","gdp_yoy","pi","pi_yoy","si","si_yoy","ti","ti_yoy"],"items":[["2019Q4",990865.1,6.1,70466.7,3.1,386165.3,5.7,534233.1,6.9],["2019Q3",712845.4,6.2,43005.0,2.9,276912.5,5.6,392927.9,7.0]]}}`))
	})

	items, err := api.CNGDP(context.Background(), &CNGDPParams{
		Quarter: "2019Q4",
		Fields: []string{
			CNGDPFieldQuarter,
			CNGDPFieldGdp,
			CNGDPFieldGdpYoy,
			CNGDPFieldPi,
			CNGDPFieldPiYoy,
			CNGDPFieldSi,
			CNGDPFieldSiYoy,
			CNGDPFieldTi,
			CNGDPFieldTiYoy,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "cn_gdp" {
		t.Fatalf("expected api_name %q, got %v", "cn_gdp", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "quarter,gdp,gdp_yoy,pi,pi_yoy,si,si_yoy,ti,ti_yoy" {
		t.Fatalf("expected fields %q, got %v", "quarter,gdp,gdp_yoy,pi,pi_yoy,si,si_yoy,ti,ti_yoy", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["q"]; got != "2019Q4" {
		t.Fatalf("expected q %q, got %v", "2019Q4", got)
	}

	if _, ok := params["start_q"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.Quarter != "2019Q4" {
		t.Errorf("expected quarter %q, got %q", "2019Q4", first.Quarter)
	}
	if first.Gdp != 990865.1 {
		t.Errorf("expected gdp %v, got %v", 990865.1, first.Gdp)
	}
	if first.GdpYoy != 6.1 {
		t.Errorf("expected gdp_yoy %v, got %v", 6.1, first.GdpYoy)
	}
	if first.Pi != 70466.7 {
		t.Errorf("expected pi %v, got %v", 70466.7, first.Pi)
	}
	if first.PiYoy != 3.1 {
		t.Errorf("expected pi_yoy %v, got %v", 3.1, first.PiYoy)
	}
	if first.Si != 386165.3 {
		t.Errorf("expected si %v, got %v", 386165.3, first.Si)
	}
	if first.SiYoy != 5.7 {
		t.Errorf("expected si_yoy %v, got %v", 5.7, first.SiYoy)
	}
	if first.Ti != 534233.1 {
		t.Errorf("expected ti %v, got %v", 534233.1, first.Ti)
	}
	if first.TiYoy != 6.9 {
		t.Errorf("expected ti_yoy %v, got %v", 6.9, first.TiYoy)
	}

	second := items[1]
	if second.Quarter != "2019Q3" {
		t.Errorf("expected quarter %q, got %q", "2019Q3", second.Quarter)
	}
	if second.Gdp != 712845.4 {
		t.Errorf("expected gdp %v, got %v", 712845.4, second.Gdp)
	}
	if second.GdpYoy != 6.2 {
		t.Errorf("expected gdp_yoy %v, got %v", 6.2, second.GdpYoy)
	}
	if second.Pi != 43005.0 {
		t.Errorf("expected pi %v, got %v", 43005.0, second.Pi)
	}
	if second.PiYoy != 2.9 {
		t.Errorf("expected pi_yoy %v, got %v", 2.9, second.PiYoy)
	}
	if second.Si != 276912.5 {
		t.Errorf("expected si %v, got %v", 276912.5, second.Si)
	}
	if second.SiYoy != 5.6 {
		t.Errorf("expected si_yoy %v, got %v", 5.6, second.SiYoy)
	}
	if second.Ti != 392927.9 {
		t.Errorf("expected ti %v, got %v", 392927.9, second.Ti)
	}
	if second.TiYoy != 7.0 {
		t.Errorf("expected ti_yoy %v, got %v", 7.0, second.TiYoy)
	}
}

func TestCNGDPAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["quarter","gdp","gdp_yoy","pi","pi_yoy","si","si_yoy","ti","ti_yoy"],"items":[["quarter",2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5]]}}`))
	})

	items, err := api.CNGDP(context.Background(), &CNGDPParams{
		Quarter: "2019Q4",
		Fields:  cngdpFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "quarter,gdp,gdp_yoy,pi,pi_yoy,si,si_yoy,ti,ti_yoy"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &CNGDPItem{
		Quarter: "quarter",
		Gdp:     2.5,
		GdpYoy:  3.5,
		Pi:      4.5,
		PiYoy:   5.5,
		Si:      6.5,
		SiYoy:   7.5,
		Ti:      8.5,
		TiYoy:   9.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestCNGDPAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.CNGDP(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestCNGDPWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.CNGDP(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestCNGDPAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.CNGDP(context.Background(), &CNGDPParams{
		Quarter:      "2019Q4",
		StartQuarter: "2019Q1",
		EndQuarter:   "2019Q4",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"q":       "2019Q4",
		"start_q": "2019Q1",
		"end_q":   "2019Q4",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestCNGDPInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *CNGDPParams
	}{
		{"unknown field", &CNGDPParams{Quarter: "2019Q4", Fields: []string{CNGDPFieldQuarter, "gross_margin"}}},
		{"empty field", &CNGDPParams{Quarter: "2019Q4", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.CNGDP(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestCNGDPInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &CNGDPParams{
		Quarter: "2019Q4",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.CNGDP(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestCNGDPDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.CNGDP(context.Background(), &CNGDPParams{
		Quarter: "2019Q4",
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

func TestCNGDPDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","gdp"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.CNGDP(context.Background(), &CNGDPParams{
		Quarter: "2019Q4",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestCNGDPParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params CNGDPParams
		want   string
	}{
		{
			name: "every parameter",
			params: CNGDPParams{
				Quarter:      "2019Q4",
				StartQuarter: "2019Q1",
				EndQuarter:   "2019Q4",
			},
			want: `{"q":"2019Q4","start_q":"2019Q1","end_q":"2019Q4"}`,
		},
		{
			name:   "no parameter",
			params: CNGDPParams{},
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
