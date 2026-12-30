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

func TestIndexIndustryMemberCI(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["l2_code","l1_name","ts_code","name"],"items":[["CI005835.CI","电子","301628.SZ","强达电路"],["CI005835.CI","电子","920060.BJ","万源通"]]}}`))
	})

	items, err := api.IndustryMemberCI(context.Background(), &IndexIndustryMemberCIParams{
		L2Code: "CI005835.CI",
		Fields: []string{
			IndexIndustryMemberCIFieldL2Code,
			IndexIndustryMemberCIFieldL1Name,
			IndexIndustryMemberCIFieldTSCode,
			IndexIndustryMemberCIFieldName,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "ci_index_member" {
		t.Fatalf("expected api_name %q, got %v", "ci_index_member", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "l2_code,l1_name,ts_code,name" {
		t.Fatalf("expected fields %q, got %v", "l2_code,l1_name,ts_code,name", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["l2_code"]; got != "CI005835.CI" {
		t.Fatalf("expected l2_code %q, got %v", "CI005835.CI", got)
	}

	if _, ok := params["l1_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.L2Code != "CI005835.CI" {
		t.Errorf("expected l2_code %q, got %q", "CI005835.CI", first.L2Code)
	}
	if first.L1Name != "电子" {
		t.Errorf("expected l1_name %q, got %q", "电子", first.L1Name)
	}
	if first.TSCode != "301628.SZ" {
		t.Errorf("expected ts_code %q, got %q", "301628.SZ", first.TSCode)
	}
	if first.Name != "强达电路" {
		t.Errorf("expected name %q, got %q", "强达电路", first.Name)
	}

	second := items[1]
	if second.L2Code != "CI005835.CI" {
		t.Errorf("expected l2_code %q, got %q", "CI005835.CI", second.L2Code)
	}
	if second.L1Name != "电子" {
		t.Errorf("expected l1_name %q, got %q", "电子", second.L1Name)
	}
	if second.TSCode != "920060.BJ" {
		t.Errorf("expected ts_code %q, got %q", "920060.BJ", second.TSCode)
	}
	if second.Name != "万源通" {
		t.Errorf("expected name %q, got %q", "万源通", second.Name)
	}
}

func TestIndexIndustryMemberCIAllFields(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["l1_code","l1_name","l2_code","l2_name","l3_code","l3_name","ts_code","name","in_date","out_date","is_new"],"items":[["l1_code","l1_name","l2_code","l2_name","l3_code","l3_name","ts_code","name","in_date","out_date","is_new"]]}}`))
	})

	items, err := api.IndustryMemberCI(context.Background(), &IndexIndustryMemberCIParams{
		L2Code: "CI005835.CI",
		Fields: IndexIndustryMemberCIFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "l1_code,l1_name,l2_code,l2_name,l3_code,l3_name,ts_code,name,in_date,out_date,is_new"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &IndexIndustryMemberCIItem{
		L1Code:  "l1_code",
		L1Name:  "l1_name",
		L2Code:  "l2_code",
		L2Name:  "l2_name",
		L3Code:  "l3_code",
		L3Name:  "l3_name",
		TSCode:  "ts_code",
		Name:    "name",
		InDate:  "in_date",
		OutDate: "out_date",
		IsNew:   "is_new",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestIndexIndustryMemberCIAPIError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.IndustryMemberCI(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestIndexIndustryMemberCIWithoutData(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.IndustryMemberCI(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestIndexIndustryMemberCIAllParams(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.IndustryMemberCI(context.Background(), &IndexIndustryMemberCIParams{
		L1Code: "CI005001.CI",
		L2Code: "CI005835.CI",
		L3Code: "CI005836.CI",
		TSCode: "301628.SZ",
		IsNew:  IndexIndustryMemberCIIsNewYes,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"l1_code": "CI005001.CI",
		"l2_code": "CI005835.CI",
		"l3_code": "CI005836.CI",
		"ts_code": "301628.SZ",
		"is_new":  "Y",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestIndexIndustryMemberCIInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *IndexIndustryMemberCIParams
	}{
		{"ts_code without suffix", &IndexIndustryMemberCIParams{L2Code: "CI005835.CI", TSCode: "600000"}},
		{"ts_code with an unknown suffix", &IndexIndustryMemberCIParams{L2Code: "CI005835.CI", TSCode: "600000.HK"}},
		{"ts_code with a space", &IndexIndustryMemberCIParams{L2Code: "CI005835.CI", TSCode: "600000.SH, 600036.SH"}},
		{"unknown is_new", &IndexIndustryMemberCIParams{L2Code: "CI005835.CI", IsNew: "X"}},
		{"unknown field", &IndexIndustryMemberCIParams{L2Code: "CI005835.CI", Fields: []string{IndexIndustryMemberCIFieldL1Code, "gross_margin"}}},
		{"empty field", &IndexIndustryMemberCIParams{L2Code: "CI005835.CI", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.IndustryMemberCI(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexIndustryMemberCIInvalidRequestOption(t *testing.T) {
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

	params := &IndexIndustryMemberCIParams{
		L2Code: "CI005835.CI",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.IndustryMemberCI(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexIndustryMemberCIDoesNotPaginate(t *testing.T) {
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

	if _, err := api.IndustryMemberCI(context.Background(), &IndexIndustryMemberCIParams{
		L2Code: "CI005835.CI",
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

func TestIndexIndustryMemberCIDecodeError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","l1_code"],"items":[["600000.SH",123]]}}`))
	})

	items, err := api.IndustryMemberCI(context.Background(), &IndexIndustryMemberCIParams{
		L2Code: "CI005835.CI",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestIndexIndustryMemberCIParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params IndexIndustryMemberCIParams
		want   string
	}{
		{
			name: "every parameter",
			params: IndexIndustryMemberCIParams{
				L1Code: "CI005001.CI",
				L2Code: "CI005835.CI",
				L3Code: "CI005836.CI",
				TSCode: "301628.SZ",
				IsNew:  IndexIndustryMemberCIIsNewYes,
			},
			want: `{"l1_code":"CI005001.CI","l2_code":"CI005835.CI","l3_code":"CI005836.CI","ts_code":"301628.SZ","is_new":"Y"}`,
		},
		{
			name:   "no parameter",
			params: IndexIndustryMemberCIParams{},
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
