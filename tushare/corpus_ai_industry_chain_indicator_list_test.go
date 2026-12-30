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

func TestAIIndustryChainIndicatorList(t *testing.T) {
	var body map[string]any

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ind_name","cat_name","mod_name","unit","freq","src_org","start_date"],"items":[["ts_code","ind_name","cat_name","mod_name","unit","freq","src_org","start_date"]]}}`))
	})

	items, err := api.AIIndustryChainIndicatorList(context.Background(), &AIIndustryChainIndicatorListParams{
		TSCode:  "arr.openai",
		IndName: "OpenAI ARR",
		CatName: "Anthropic 与 OpenAI 年化 ARR",
		Fields: []string{
			AIIndustryChainIndicatorListFieldTSCode,
			AIIndustryChainIndicatorListFieldIndName,
			AIIndustryChainIndicatorListFieldCatName,
			AIIndustryChainIndicatorListFieldModName,
			AIIndustryChainIndicatorListFieldUnit,
			AIIndustryChainIndicatorListFieldFreq,
			AIIndustryChainIndicatorListFieldSrcOrg,
			AIIndustryChainIndicatorListFieldStartDate,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "aichain_ind" {
		t.Fatalf("expected api_name %q, got %v", "aichain_ind", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,ind_name,cat_name,mod_name,unit,freq,src_org,start_date" {
		t.Fatalf("expected fields %q, got %v", "ts_code,ind_name,cat_name,mod_name,unit,freq,src_org,start_date", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"ts_code":  "arr.openai",
		"ind_name": "OpenAI ARR",
		"cat_name": "Anthropic 与 OpenAI 年化 ARR",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &AIIndustryChainIndicatorListItem{
		TSCode:    "ts_code",
		IndName:   "ind_name",
		CatName:   "cat_name",
		ModName:   "mod_name",
		Unit:      "unit",
		Freq:      "freq",
		SrcOrg:    "src_org",
		StartDate: "start_date",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestAIIndustryChainIndicatorListParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params AIIndustryChainIndicatorListParams
		want   string
	}{
		{
			name: "every parameter",
			params: AIIndustryChainIndicatorListParams{
				TSCode:  "arr.openai",
				IndName: "OpenAI ARR",
				CatName: "Anthropic 与 OpenAI 年化 ARR",
			},
			want: `{"ts_code":"arr.openai","ind_name":"OpenAI ARR","cat_name":"Anthropic 与 OpenAI 年化 ARR"}`,
		},
		{
			name:   "no parameter",
			params: AIIndustryChainIndicatorListParams{},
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

func TestAIIndustryChainIndicatorListInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *AIIndustryChainIndicatorListParams
	}{
		{
			name: "unknown field",
			params: &AIIndustryChainIndicatorListParams{
				TSCode:  "arr.openai",
				IndName: "OpenAI ARR",
				CatName: "Anthropic 与 OpenAI 年化 ARR",
				Fields: []string{
					AIIndustryChainIndicatorListFieldTSCode,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &AIIndustryChainIndicatorListParams{
				TSCode:  "arr.openai",
				IndName: "OpenAI ARR",
				CatName: "Anthropic 与 OpenAI 年化 ARR",
				Fields:  []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.AIIndustryChainIndicatorList(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestAIIndustryChainIndicatorListAPIError(t *testing.T) {
	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.AIIndustryChainIndicatorList(context.Background(), &AIIndustryChainIndicatorListParams{
		TSCode:  "arr.openai",
		IndName: "OpenAI ARR",
		CatName: "Anthropic 与 OpenAI 年化 ARR",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestAIIndustryChainIndicatorListWithoutData(t *testing.T) {
	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.AIIndustryChainIndicatorList(context.Background(), &AIIndustryChainIndicatorListParams{
		TSCode:  "arr.openai",
		IndName: "OpenAI ARR",
		CatName: "Anthropic 与 OpenAI 年化 ARR",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestAIIndustryChainIndicatorListDecodeError(t *testing.T) {
	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ind_name","cat_name","mod_name","unit","freq","src_org","start_date"],"items":[[1,"ind_name","cat_name","mod_name","unit","freq","src_org","start_date"]]}}`))
	})

	items, err := api.AIIndustryChainIndicatorList(context.Background(), &AIIndustryChainIndicatorListParams{
		TSCode:  "arr.openai",
		IndName: "OpenAI ARR",
		CatName: "Anthropic 与 OpenAI 年化 ARR",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestAIIndustryChainIndicatorListDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.AIIndustryChainIndicatorList(context.Background(), &AIIndustryChainIndicatorListParams{
		TSCode:  "arr.openai",
		IndName: "OpenAI ARR",
		CatName: "Anthropic 与 OpenAI 年化 ARR",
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

func TestAIIndustryChainIndicatorListInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &AIIndustryChainIndicatorListParams{
		TSCode:  "arr.openai",
		IndName: "OpenAI ARR",
		CatName: "Anthropic 与 OpenAI 年化 ARR",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.AIIndustryChainIndicatorList(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestAIIndustryChainIndicatorListNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.AIIndustryChainIndicatorList(context.Background(), nil)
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
