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

func TestIndexIndustryClassificationSW(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["index_code","industry_name","parent_code","level","industry_code","is_pub","src"],"items":[["801010.SI","农林牧渔","0","L1","110000","1","SW"],["801016.SI","种植业","110000","L2","110100","1","SW"]]}}`))
	})

	items, err := api.IndustryClassificationSW(context.Background(), &IndexIndustryClassificationSWParams{
		Level: IndexIndustryClassificationSWLevelL1,
		Src:   IndexIndustryClassificationSWSrcSW2021,
		Fields: []string{
			IndexIndustryClassificationSWFieldIndexCode,
			IndexIndustryClassificationSWFieldIndustryName,
			IndexIndustryClassificationSWFieldParentCode,
			IndexIndustryClassificationSWFieldLevel,
			IndexIndustryClassificationSWFieldIndustryCode,
			IndexIndustryClassificationSWFieldIsPub,
			IndexIndustryClassificationSWFieldSrc,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "index_classify" {
		t.Fatalf("expected api_name %q, got %v", "index_classify", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "index_code,industry_name,parent_code,level,industry_code,is_pub,src" {
		t.Fatalf("expected fields %q, got %v", "index_code,industry_name,parent_code,level,industry_code,is_pub,src", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["level"]; got != "L1" {
		t.Fatalf("expected level %q, got %v", "L1", got)
	}

	if got := params["src"]; got != "SW2021" {
		t.Fatalf("expected src %q, got %v", "SW2021", got)
	}

	if _, ok := params["index_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.IndexCode != "801010.SI" {
		t.Errorf("expected index_code %q, got %q", "801010.SI", first.IndexCode)
	}
	if first.IndustryName != "农林牧渔" {
		t.Errorf("expected industry_name %q, got %q", "农林牧渔", first.IndustryName)
	}
	if first.ParentCode != "0" {
		t.Errorf("expected parent_code %q, got %q", "0", first.ParentCode)
	}
	if first.Level != "L1" {
		t.Errorf("expected level %q, got %q", "L1", first.Level)
	}
	if first.IndustryCode != "110000" {
		t.Errorf("expected industry_code %q, got %q", "110000", first.IndustryCode)
	}
	if first.IsPub != "1" {
		t.Errorf("expected is_pub %q, got %q", "1", first.IsPub)
	}
	if first.Src != "SW" {
		t.Errorf("expected src %q, got %q", "SW", first.Src)
	}

	second := items[1]
	if second.IndexCode != "801016.SI" {
		t.Errorf("expected index_code %q, got %q", "801016.SI", second.IndexCode)
	}
	if second.IndustryName != "种植业" {
		t.Errorf("expected industry_name %q, got %q", "种植业", second.IndustryName)
	}
	if second.ParentCode != "110000" {
		t.Errorf("expected parent_code %q, got %q", "110000", second.ParentCode)
	}
	if second.Level != "L2" {
		t.Errorf("expected level %q, got %q", "L2", second.Level)
	}
	if second.IndustryCode != "110100" {
		t.Errorf("expected industry_code %q, got %q", "110100", second.IndustryCode)
	}
	if second.IsPub != "1" {
		t.Errorf("expected is_pub %q, got %q", "1", second.IsPub)
	}
	if second.Src != "SW" {
		t.Errorf("expected src %q, got %q", "SW", second.Src)
	}
}

func TestIndexIndustryClassificationSWAllFields(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["index_code","industry_name","parent_code","level","industry_code","is_pub","src"],"items":[["index_code","industry_name","parent_code","level","industry_code","is_pub","src"]]}}`))
	})

	items, err := api.IndustryClassificationSW(context.Background(), &IndexIndustryClassificationSWParams{
		Level:  IndexIndustryClassificationSWLevelL1,
		Src:    IndexIndustryClassificationSWSrcSW2021,
		Fields: indexIndustryClassificationSWFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "index_code,industry_name,parent_code,level,industry_code,is_pub,src"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &IndexIndustryClassificationSWItem{
		IndexCode:    "index_code",
		IndustryName: "industry_name",
		ParentCode:   "parent_code",
		Level:        "level",
		IndustryCode: "industry_code",
		IsPub:        "is_pub",
		Src:          "src",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestIndexIndustryClassificationSWAPIError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.IndustryClassificationSW(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestIndexIndustryClassificationSWWithoutData(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.IndustryClassificationSW(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestIndexIndustryClassificationSWAllParams(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.IndustryClassificationSW(context.Background(), &IndexIndustryClassificationSWParams{
		IndexCode:  "801010.SI",
		Level:      IndexIndustryClassificationSWLevelL1,
		ParentCode: "0",
		Src:        IndexIndustryClassificationSWSrcSW2021,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"index_code":  "801010.SI",
		"level":       "L1",
		"parent_code": "0",
		"src":         "SW2021",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestIndexIndustryClassificationSWInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *IndexIndustryClassificationSWParams
	}{
		{"unknown level", &IndexIndustryClassificationSWParams{Src: IndexIndustryClassificationSWSrcSW2021, Level: "L4"}},
		{"unknown src", &IndexIndustryClassificationSWParams{Level: IndexIndustryClassificationSWLevelL1, Src: "SW2025"}},
		{"unknown field", &IndexIndustryClassificationSWParams{Level: IndexIndustryClassificationSWLevelL1, Src: IndexIndustryClassificationSWSrcSW2021, Fields: []string{IndexIndustryClassificationSWFieldIndexCode, "gross_margin"}}},
		{"empty field", &IndexIndustryClassificationSWParams{Level: IndexIndustryClassificationSWLevelL1, Src: IndexIndustryClassificationSWSrcSW2021, Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.IndustryClassificationSW(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexIndustryClassificationSWInvalidRequestOption(t *testing.T) {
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

	params := &IndexIndustryClassificationSWParams{
		Level: IndexIndustryClassificationSWLevelL1,
		Src:   IndexIndustryClassificationSWSrcSW2021,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.IndustryClassificationSW(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexIndustryClassificationSWDoesNotPaginate(t *testing.T) {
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

	if _, err := api.IndustryClassificationSW(context.Background(), &IndexIndustryClassificationSWParams{
		Level: IndexIndustryClassificationSWLevelL1,
		Src:   IndexIndustryClassificationSWSrcSW2021,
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

func TestIndexIndustryClassificationSWDecodeError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","index_code"],"items":[["600000.SH",123]]}}`))
	})

	items, err := api.IndustryClassificationSW(context.Background(), &IndexIndustryClassificationSWParams{
		Level: IndexIndustryClassificationSWLevelL1,
		Src:   IndexIndustryClassificationSWSrcSW2021,
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestIndexIndustryClassificationSWParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params IndexIndustryClassificationSWParams
		want   string
	}{
		{
			name: "every parameter",
			params: IndexIndustryClassificationSWParams{
				IndexCode:  "801010.SI",
				Level:      IndexIndustryClassificationSWLevelL1,
				ParentCode: "0",
				Src:        IndexIndustryClassificationSWSrcSW2021,
			},
			want: `{"index_code":"801010.SI","level":"L1","parent_code":"0","src":"SW2021"}`,
		},
		{
			name:   "no parameter",
			params: IndexIndustryClassificationSWParams{},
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
