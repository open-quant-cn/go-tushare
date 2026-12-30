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

func TestCNEconomicReleaseSchedule(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["month","publish_date","title","issuing_org","data_api"],"items":[["202604","20260410","居民消费价格指数月度报告","国家统计局","cn_cpi"],["202604","20260410","工业生产者价格指数月度报告","国家统计局","cn_ppi"]]}}`))
	})

	items, err := api.CNEconomicReleaseSchedule(context.Background(), &CNEconomicReleaseScheduleParams{
		Month: "202604",
		Fields: []string{
			CNEconomicReleaseScheduleFieldMonth,
			CNEconomicReleaseScheduleFieldPublishDate,
			CNEconomicReleaseScheduleFieldTitle,
			CNEconomicReleaseScheduleFieldIssuingOrg,
			CNEconomicReleaseScheduleFieldDataAPI,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "cn_schedule" {
		t.Fatalf("expected api_name %q, got %v", "cn_schedule", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "month,publish_date,title,issuing_org,data_api" {
		t.Fatalf("expected fields %q, got %v", "month,publish_date,title,issuing_org,data_api", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["m"]; got != "202604" {
		t.Fatalf("expected m %q, got %v", "202604", got)
	}

	if _, ok := params["title"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.Month != "202604" {
		t.Errorf("expected month %q, got %q", "202604", first.Month)
	}
	if first.PublishDate != "20260410" {
		t.Errorf("expected publish_date %q, got %q", "20260410", first.PublishDate)
	}
	if first.Title != "居民消费价格指数月度报告" {
		t.Errorf("expected title %q, got %q", "居民消费价格指数月度报告", first.Title)
	}
	if first.IssuingOrg != "国家统计局" {
		t.Errorf("expected issuing_org %q, got %q", "国家统计局", first.IssuingOrg)
	}
	if first.DataAPI != "cn_cpi" {
		t.Errorf("expected data_api %q, got %q", "cn_cpi", first.DataAPI)
	}

	second := items[1]
	if second.Month != "202604" {
		t.Errorf("expected month %q, got %q", "202604", second.Month)
	}
	if second.PublishDate != "20260410" {
		t.Errorf("expected publish_date %q, got %q", "20260410", second.PublishDate)
	}
	if second.Title != "工业生产者价格指数月度报告" {
		t.Errorf("expected title %q, got %q", "工业生产者价格指数月度报告", second.Title)
	}
	if second.IssuingOrg != "国家统计局" {
		t.Errorf("expected issuing_org %q, got %q", "国家统计局", second.IssuingOrg)
	}
	if second.DataAPI != "cn_ppi" {
		t.Errorf("expected data_api %q, got %q", "cn_ppi", second.DataAPI)
	}
}

func TestCNEconomicReleaseScheduleAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["month","publish_date","title","issuing_org","data_api"],"items":[["month","publish_date","title","issuing_org","data_api"]]}}`))
	})

	items, err := api.CNEconomicReleaseSchedule(context.Background(), &CNEconomicReleaseScheduleParams{
		Month:  "202604",
		Fields: CnEconomicReleaseScheduleFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "month,publish_date,title,issuing_org,data_api"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &CNEconomicReleaseScheduleItem{
		Month:       "month",
		PublishDate: "publish_date",
		Title:       "title",
		IssuingOrg:  "issuing_org",
		DataAPI:     "data_api",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestCNEconomicReleaseScheduleAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.CNEconomicReleaseSchedule(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestCNEconomicReleaseScheduleWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.CNEconomicReleaseSchedule(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestCNEconomicReleaseScheduleAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.CNEconomicReleaseSchedule(context.Background(), &CNEconomicReleaseScheduleParams{
		Month: "202604",
		Title: "居民消费价格指数月度报告",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"m":     "202604",
		"title": "居民消费价格指数月度报告",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestCNEconomicReleaseScheduleInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *CNEconomicReleaseScheduleParams
	}{
		{"unknown field", &CNEconomicReleaseScheduleParams{Month: "202604", Fields: []string{CNEconomicReleaseScheduleFieldMonth, "gross_margin"}}},
		{"empty field", &CNEconomicReleaseScheduleParams{Month: "202604", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.CNEconomicReleaseSchedule(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestCNEconomicReleaseScheduleInvalidRequestOption(t *testing.T) {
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

	params := &CNEconomicReleaseScheduleParams{
		Month: "202604",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.CNEconomicReleaseSchedule(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestCNEconomicReleaseScheduleDoesNotPaginate(t *testing.T) {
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

	if _, err := api.CNEconomicReleaseSchedule(context.Background(), &CNEconomicReleaseScheduleParams{
		Month: "202604",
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

func TestCNEconomicReleaseScheduleDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","month"],"items":[["600000.SH",123]]}}`))
	})

	items, err := api.CNEconomicReleaseSchedule(context.Background(), &CNEconomicReleaseScheduleParams{
		Month: "202604",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestCNEconomicReleaseScheduleParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params CNEconomicReleaseScheduleParams
		want   string
	}{
		{
			name: "every parameter",
			params: CNEconomicReleaseScheduleParams{
				Month: "202604",
				Title: "居民消费价格指数月度报告",
			},
			want: `{"m":"202604","title":"居民消费价格指数月度报告"}`,
		},
		{
			name:   "no parameter",
			params: CNEconomicReleaseScheduleParams{},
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
