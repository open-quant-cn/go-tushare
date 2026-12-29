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

func TestCNPMI(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["month","pmi010000","pmi010100","pmi010200","pmi010300","pmi010400","pmi010401","pmi010402"],"items":[["202403",50.8,51.1,50.6,50.3,52.2,52.7,51.5],["202402",49.1,50.4,49.1,46.4,49.8,51.2,49.6]]}}`))
	})

	items, err := api.CNPMI(context.Background(), &CNPMIParams{
		Month: "202403",
		Fields: []string{
			CNPMIFieldMonth,
			CNPMIFieldPmi010000,
			CNPMIFieldPmi010100,
			CNPMIFieldPmi010200,
			CNPMIFieldPmi010300,
			CNPMIFieldPmi010400,
			CNPMIFieldPmi010401,
			CNPMIFieldPmi010402,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "cn_pmi" {
		t.Fatalf("expected api_name %q, got %v", "cn_pmi", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "month,pmi010000,pmi010100,pmi010200,pmi010300,pmi010400,pmi010401,pmi010402" {
		t.Fatalf("expected fields %q, got %v", "month,pmi010000,pmi010100,pmi010200,pmi010300,pmi010400,pmi010401,pmi010402", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["m"]; got != "202403" {
		t.Fatalf("expected m %q, got %v", "202403", got)
	}

	if _, ok := params["start_m"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.Month != "202403" {
		t.Errorf("expected month %q, got %q", "202403", first.Month)
	}
	if first.Pmi010000 != 50.8 {
		t.Errorf("expected pmi010000 %v, got %v", 50.8, first.Pmi010000)
	}
	if first.Pmi010100 != 51.1 {
		t.Errorf("expected pmi010100 %v, got %v", 51.1, first.Pmi010100)
	}
	if first.Pmi010200 != 50.6 {
		t.Errorf("expected pmi010200 %v, got %v", 50.6, first.Pmi010200)
	}
	if first.Pmi010300 != 50.3 {
		t.Errorf("expected pmi010300 %v, got %v", 50.3, first.Pmi010300)
	}
	if first.Pmi010400 != 52.2 {
		t.Errorf("expected pmi010400 %v, got %v", 52.2, first.Pmi010400)
	}
	if first.Pmi010401 != 52.7 {
		t.Errorf("expected pmi010401 %v, got %v", 52.7, first.Pmi010401)
	}
	if first.Pmi010402 != 51.5 {
		t.Errorf("expected pmi010402 %v, got %v", 51.5, first.Pmi010402)
	}

	second := items[1]
	if second.Month != "202402" {
		t.Errorf("expected month %q, got %q", "202402", second.Month)
	}
	if second.Pmi010000 != 49.1 {
		t.Errorf("expected pmi010000 %v, got %v", 49.1, second.Pmi010000)
	}
	if second.Pmi010100 != 50.4 {
		t.Errorf("expected pmi010100 %v, got %v", 50.4, second.Pmi010100)
	}
	if second.Pmi010200 != 49.1 {
		t.Errorf("expected pmi010200 %v, got %v", 49.1, second.Pmi010200)
	}
	if second.Pmi010300 != 46.4 {
		t.Errorf("expected pmi010300 %v, got %v", 46.4, second.Pmi010300)
	}
	if second.Pmi010400 != 49.8 {
		t.Errorf("expected pmi010400 %v, got %v", 49.8, second.Pmi010400)
	}
	if second.Pmi010401 != 51.2 {
		t.Errorf("expected pmi010401 %v, got %v", 51.2, second.Pmi010401)
	}
	if second.Pmi010402 != 49.6 {
		t.Errorf("expected pmi010402 %v, got %v", 49.6, second.Pmi010402)
	}
}

func TestCNPMIAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["month","pmi010000","pmi010100","pmi010200","pmi010300","pmi010400","pmi010401","pmi010402","pmi010403","pmi010500","pmi010501","pmi010502","pmi010503","pmi010600","pmi010601","pmi010602","pmi010603","pmi010700","pmi010701","pmi010702","pmi010703","pmi010800","pmi010801","pmi010802","pmi010803","pmi010900","pmi011000","pmi011100","pmi011200","pmi011300","pmi011400","pmi011500","pmi011600","pmi011700","pmi011800","pmi011900","pmi012000","pmi020100","pmi020101","pmi020102","pmi020200","pmi020201","pmi020202","pmi020300","pmi020301","pmi020302","pmi020400","pmi020401","pmi020402","pmi020500","pmi020501","pmi020502","pmi020600","pmi020601","pmi020602","pmi020700","pmi020800","pmi020900","pmi021000","pmi030000"],"items":[["month",2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5,14.5,15.5,16.5,17.5,18.5,19.5,20.5,21.5,22.5,23.5,24.5,25.5,26.5,27.5,28.5,29.5,30.5,31.5,32.5,33.5,34.5,35.5,36.5,37.5,38.5,39.5,40.5,41.5,42.5,43.5,44.5,45.5,46.5,47.5,48.5,49.5,50.5,51.5,52.5,53.5,54.5,55.5,56.5,57.5,58.5,59.5,60.5]]}}`))
	})

	items, err := api.CNPMI(context.Background(), &CNPMIParams{
		Month:  "202403",
		Fields: cnpmiFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "month,pmi010000,pmi010100,pmi010200,pmi010300,pmi010400,pmi010401,pmi010402,pmi010403,pmi010500,pmi010501,pmi010502,pmi010503,pmi010600,pmi010601,pmi010602,pmi010603,pmi010700,pmi010701,pmi010702,pmi010703,pmi010800,pmi010801,pmi010802,pmi010803,pmi010900,pmi011000,pmi011100,pmi011200,pmi011300,pmi011400,pmi011500,pmi011600,pmi011700,pmi011800,pmi011900,pmi012000,pmi020100,pmi020101,pmi020102,pmi020200,pmi020201,pmi020202,pmi020300,pmi020301,pmi020302,pmi020400,pmi020401,pmi020402,pmi020500,pmi020501,pmi020502,pmi020600,pmi020601,pmi020602,pmi020700,pmi020800,pmi020900,pmi021000,pmi030000"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &CNPMIItem{
		Month:     "month",
		Pmi010000: 2.5,
		Pmi010100: 3.5,
		Pmi010200: 4.5,
		Pmi010300: 5.5,
		Pmi010400: 6.5,
		Pmi010401: 7.5,
		Pmi010402: 8.5,
		Pmi010403: 9.5,
		Pmi010500: 10.5,
		Pmi010501: 11.5,
		Pmi010502: 12.5,
		Pmi010503: 13.5,
		Pmi010600: 14.5,
		Pmi010601: 15.5,
		Pmi010602: 16.5,
		Pmi010603: 17.5,
		Pmi010700: 18.5,
		Pmi010701: 19.5,
		Pmi010702: 20.5,
		Pmi010703: 21.5,
		Pmi010800: 22.5,
		Pmi010801: 23.5,
		Pmi010802: 24.5,
		Pmi010803: 25.5,
		Pmi010900: 26.5,
		Pmi011000: 27.5,
		Pmi011100: 28.5,
		Pmi011200: 29.5,
		Pmi011300: 30.5,
		Pmi011400: 31.5,
		Pmi011500: 32.5,
		Pmi011600: 33.5,
		Pmi011700: 34.5,
		Pmi011800: 35.5,
		Pmi011900: 36.5,
		Pmi012000: 37.5,
		Pmi020100: 38.5,
		Pmi020101: 39.5,
		Pmi020102: 40.5,
		Pmi020200: 41.5,
		Pmi020201: 42.5,
		Pmi020202: 43.5,
		Pmi020300: 44.5,
		Pmi020301: 45.5,
		Pmi020302: 46.5,
		Pmi020400: 47.5,
		Pmi020401: 48.5,
		Pmi020402: 49.5,
		Pmi020500: 50.5,
		Pmi020501: 51.5,
		Pmi020502: 52.5,
		Pmi020600: 53.5,
		Pmi020601: 54.5,
		Pmi020602: 55.5,
		Pmi020700: 56.5,
		Pmi020800: 57.5,
		Pmi020900: 58.5,
		Pmi021000: 59.5,
		Pmi030000: 60.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestCNPMIAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.CNPMI(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestCNPMIWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.CNPMI(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestCNPMIAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.CNPMI(context.Background(), &CNPMIParams{
		Month:      "202403",
		StartMonth: "202401",
		EndMonth:   "202403",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"m":       "202403",
		"start_m": "202401",
		"end_m":   "202403",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestCNPMIInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *CNPMIParams
	}{
		{"unknown field", &CNPMIParams{Month: "202403", Fields: []string{CNPMIFieldMonth, "gross_margin"}}},
		{"empty field", &CNPMIParams{Month: "202403", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.CNPMI(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestCNPMIInvalidRequestOption(t *testing.T) {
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

	params := &CNPMIParams{
		Month: "202403",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.CNPMI(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestCNPMIDoesNotPaginate(t *testing.T) {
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

	if _, err := api.CNPMI(context.Background(), &CNPMIParams{
		Month: "202403",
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

func TestCNPMIDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","pmi010000"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.CNPMI(context.Background(), &CNPMIParams{
		Month: "202403",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestCNPMIParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params CNPMIParams
		want   string
	}{
		{
			name: "every parameter",
			params: CNPMIParams{
				Month:      "202403",
				StartMonth: "202401",
				EndMonth:   "202403",
			},
			want: `{"m":"202403","start_m":"202401","end_m":"202403"}`,
		},
		{
			name:   "no parameter",
			params: CNPMIParams{},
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
