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

func TestIndexIndustryMemberSW(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["l1_code","l1_name","l2_code","l2_name","l3_code","l3_name","ts_code","name","in_date"],"items":[["801050.SI","有色金属","801053.SI","贵金属","850531.SI","黄金","000506.SZ","*ST中润","20220729"],["801050.SI","有色金属","801053.SI","贵金属","850531.SI","黄金","001337.SZ","四川黄金","20230224"]]}}`))
	})

	items, err := api.IndustryMemberSW(context.Background(), &IndexIndustryMemberSWParams{
		L3Code: "850531.SI",
		Fields: []string{
			IndexIndustryMemberSWFieldL1Code,
			IndexIndustryMemberSWFieldL1Name,
			IndexIndustryMemberSWFieldL2Code,
			IndexIndustryMemberSWFieldL2Name,
			IndexIndustryMemberSWFieldL3Code,
			IndexIndustryMemberSWFieldL3Name,
			IndexIndustryMemberSWFieldTSCode,
			IndexIndustryMemberSWFieldName,
			IndexIndustryMemberSWFieldInDate,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "index_member_all" {
		t.Fatalf("expected api_name %q, got %v", "index_member_all", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "l1_code,l1_name,l2_code,l2_name,l3_code,l3_name,ts_code,name,in_date" {
		t.Fatalf("expected fields %q, got %v", "l1_code,l1_name,l2_code,l2_name,l3_code,l3_name,ts_code,name,in_date", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["l3_code"]; got != "850531.SI" {
		t.Fatalf("expected l3_code %q, got %v", "850531.SI", got)
	}

	if _, ok := params["l1_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.L1Code != "801050.SI" {
		t.Errorf("expected l1_code %q, got %q", "801050.SI", first.L1Code)
	}
	if first.L1Name != "有色金属" {
		t.Errorf("expected l1_name %q, got %q", "有色金属", first.L1Name)
	}
	if first.L2Code != "801053.SI" {
		t.Errorf("expected l2_code %q, got %q", "801053.SI", first.L2Code)
	}
	if first.L2Name != "贵金属" {
		t.Errorf("expected l2_name %q, got %q", "贵金属", first.L2Name)
	}
	if first.L3Code != "850531.SI" {
		t.Errorf("expected l3_code %q, got %q", "850531.SI", first.L3Code)
	}
	if first.L3Name != "黄金" {
		t.Errorf("expected l3_name %q, got %q", "黄金", first.L3Name)
	}
	if first.TSCode != "000506.SZ" {
		t.Errorf("expected ts_code %q, got %q", "000506.SZ", first.TSCode)
	}
	if first.Name != "*ST中润" {
		t.Errorf("expected name %q, got %q", "*ST中润", first.Name)
	}
	if first.InDate != "20220729" {
		t.Errorf("expected in_date %q, got %q", "20220729", first.InDate)
	}

	second := items[1]
	if second.L1Code != "801050.SI" {
		t.Errorf("expected l1_code %q, got %q", "801050.SI", second.L1Code)
	}
	if second.L1Name != "有色金属" {
		t.Errorf("expected l1_name %q, got %q", "有色金属", second.L1Name)
	}
	if second.L2Code != "801053.SI" {
		t.Errorf("expected l2_code %q, got %q", "801053.SI", second.L2Code)
	}
	if second.L2Name != "贵金属" {
		t.Errorf("expected l2_name %q, got %q", "贵金属", second.L2Name)
	}
	if second.L3Code != "850531.SI" {
		t.Errorf("expected l3_code %q, got %q", "850531.SI", second.L3Code)
	}
	if second.L3Name != "黄金" {
		t.Errorf("expected l3_name %q, got %q", "黄金", second.L3Name)
	}
	if second.TSCode != "001337.SZ" {
		t.Errorf("expected ts_code %q, got %q", "001337.SZ", second.TSCode)
	}
	if second.Name != "四川黄金" {
		t.Errorf("expected name %q, got %q", "四川黄金", second.Name)
	}
	if second.InDate != "20230224" {
		t.Errorf("expected in_date %q, got %q", "20230224", second.InDate)
	}
}

func TestIndexIndustryMemberSWAllFields(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["l1_code","l1_name","l2_code","l2_name","l3_code","l3_name","ts_code","name","in_date","out_date","is_new"],"items":[["l1_code","l1_name","l2_code","l2_name","l3_code","l3_name","ts_code","name","in_date","out_date","is_new"]]}}`))
	})

	items, err := api.IndustryMemberSW(context.Background(), &IndexIndustryMemberSWParams{
		L3Code: "850531.SI",
		Fields: indexIndustryMemberSWFields,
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

	want := &IndexIndustryMemberSWItem{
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

func TestIndexIndustryMemberSWAPIError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.IndustryMemberSW(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestIndexIndustryMemberSWWithoutData(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.IndustryMemberSW(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestIndexIndustryMemberSWAllParams(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.IndustryMemberSW(context.Background(), &IndexIndustryMemberSWParams{
		L1Code: "801050.SI",
		L2Code: "801053.SI",
		L3Code: "850531.SI",
		TSCode: "000506.SZ",
		IsNew:  IndexIndustryMemberSWIsNewYes,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"l1_code": "801050.SI",
		"l2_code": "801053.SI",
		"l3_code": "850531.SI",
		"ts_code": "000506.SZ",
		"is_new":  "Y",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestIndexIndustryMemberSWInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *IndexIndustryMemberSWParams
	}{
		{"ts_code without suffix", &IndexIndustryMemberSWParams{L3Code: "850531.SI", TSCode: "600000"}},
		{"ts_code with an unknown suffix", &IndexIndustryMemberSWParams{L3Code: "850531.SI", TSCode: "600000.HK"}},
		{"ts_code with a space", &IndexIndustryMemberSWParams{L3Code: "850531.SI", TSCode: "600000.SH, 600036.SH"}},
		{"unknown is_new", &IndexIndustryMemberSWParams{L3Code: "850531.SI", IsNew: "X"}},
		{"unknown field", &IndexIndustryMemberSWParams{L3Code: "850531.SI", Fields: []string{IndexIndustryMemberSWFieldL1Code, "gross_margin"}}},
		{"empty field", &IndexIndustryMemberSWParams{L3Code: "850531.SI", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.IndustryMemberSW(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexIndustryMemberSWInvalidRequestOption(t *testing.T) {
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

	params := &IndexIndustryMemberSWParams{
		L3Code: "850531.SI",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.IndustryMemberSW(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexIndustryMemberSWDoesNotPaginate(t *testing.T) {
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

	if _, err := api.IndustryMemberSW(context.Background(), &IndexIndustryMemberSWParams{
		L3Code: "850531.SI",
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

func TestIndexIndustryMemberSWDecodeError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","l1_code"],"items":[["600000.SH",123]]}}`))
	})

	items, err := api.IndustryMemberSW(context.Background(), &IndexIndustryMemberSWParams{
		L3Code: "850531.SI",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestIndexIndustryMemberSWParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params IndexIndustryMemberSWParams
		want   string
	}{
		{
			name: "every parameter",
			params: IndexIndustryMemberSWParams{
				L1Code: "801050.SI",
				L2Code: "801053.SI",
				L3Code: "850531.SI",
				TSCode: "000506.SZ",
				IsNew:  IndexIndustryMemberSWIsNewYes,
			},
			want: `{"l1_code":"801050.SI","l2_code":"801053.SI","l3_code":"850531.SI","ts_code":"000506.SZ","is_new":"Y"}`,
		},
		{
			name:   "no parameter",
			params: IndexIndustryMemberSWParams{},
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
