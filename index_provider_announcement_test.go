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

func TestIndexProviderAnnouncement(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ann_date","title","url","source","type"],"items":[["20260416","关于调整三板指数样本股的公告","https://www.csindex.com.cn/#/about/newsDetail?id=1","中证指数","指数调样"],["20260417","恒生中国高股息率指数年度指数检讨结果","https://www.hsi.com.hk/static/uploads/contents/1.pdf","恒生指数","其他"]]}}`))
	})

	items, err := api.ProviderAnnouncement(context.Background(), &IndexProviderAnnouncementParams{
		AnnDate: "20260416",
		Fields: []string{
			IndexProviderAnnouncementFieldAnnDate,
			IndexProviderAnnouncementFieldTitle,
			IndexProviderAnnouncementFieldUrl,
			IndexProviderAnnouncementFieldSource,
			IndexProviderAnnouncementFieldType,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "idx_anns" {
		t.Fatalf("expected api_name %q, got %v", "idx_anns", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ann_date,title,url,source,type" {
		t.Fatalf("expected fields %q, got %v", "ann_date,title,url,source,type", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ann_date"]; got != "20260416" {
		t.Fatalf("expected ann_date %q, got %v", "20260416", got)
	}

	if _, ok := params["start_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.AnnDate != "20260416" {
		t.Errorf("expected ann_date %q, got %q", "20260416", first.AnnDate)
	}
	if first.Title != "关于调整三板指数样本股的公告" {
		t.Errorf("expected title %q, got %q", "关于调整三板指数样本股的公告", first.Title)
	}
	if first.Url != "https://www.csindex.com.cn/#/about/newsDetail?id=1" {
		t.Errorf("expected url %q, got %q", "https://www.csindex.com.cn/#/about/newsDetail?id=1", first.Url)
	}
	if first.Source != "中证指数" {
		t.Errorf("expected source %q, got %q", "中证指数", first.Source)
	}
	if first.Type != "指数调样" {
		t.Errorf("expected type %q, got %q", "指数调样", first.Type)
	}

	second := items[1]
	if second.AnnDate != "20260417" {
		t.Errorf("expected ann_date %q, got %q", "20260417", second.AnnDate)
	}
	if second.Title != "恒生中国高股息率指数年度指数检讨结果" {
		t.Errorf("expected title %q, got %q", "恒生中国高股息率指数年度指数检讨结果", second.Title)
	}
	if second.Url != "https://www.hsi.com.hk/static/uploads/contents/1.pdf" {
		t.Errorf("expected url %q, got %q", "https://www.hsi.com.hk/static/uploads/contents/1.pdf", second.Url)
	}
	if second.Source != "恒生指数" {
		t.Errorf("expected source %q, got %q", "恒生指数", second.Source)
	}
	if second.Type != "其他" {
		t.Errorf("expected type %q, got %q", "其他", second.Type)
	}
}

func TestIndexProviderAnnouncementAllFields(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ann_date","title","url","source","type"],"items":[["ann_date","title","url","source","type"]]}}`))
	})

	items, err := api.ProviderAnnouncement(context.Background(), &IndexProviderAnnouncementParams{
		AnnDate: "20260416",
		Fields:  indexProviderAnnouncementFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ann_date,title,url,source,type"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &IndexProviderAnnouncementItem{
		AnnDate: "ann_date",
		Title:   "title",
		Url:     "url",
		Source:  "source",
		Type:    "type",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestIndexProviderAnnouncementAPIError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ProviderAnnouncement(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestIndexProviderAnnouncementWithoutData(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ProviderAnnouncement(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestIndexProviderAnnouncementAllParams(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ProviderAnnouncement(context.Background(), &IndexProviderAnnouncementParams{
		AnnDate:   "20260416",
		StartDate: "20260101",
		EndDate:   "20260416",
		Src:       IndexProviderAnnouncementSrcCSI,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ann_date":   "20260416",
		"start_date": "20260101",
		"end_date":   "20260416",
		"src":        "中证指数",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestIndexProviderAnnouncementInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *IndexProviderAnnouncementParams
	}{
		{"ann_date with dashes", &IndexProviderAnnouncementParams{AnnDate: "2018-05-02"}},
		{"ann_date out of the calendar", &IndexProviderAnnouncementParams{AnnDate: "20180532"}},
		{"start_date with dashes", &IndexProviderAnnouncementParams{AnnDate: "20260416", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &IndexProviderAnnouncementParams{AnnDate: "20260416", StartDate: "20180532"}},
		{"end_date with dashes", &IndexProviderAnnouncementParams{AnnDate: "20260416", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &IndexProviderAnnouncementParams{AnnDate: "20260416", EndDate: "20180532"}},
		{"unknown src", &IndexProviderAnnouncementParams{AnnDate: "20260416", Src: "上证指数"}},
		{"unknown field", &IndexProviderAnnouncementParams{AnnDate: "20260416", Fields: []string{IndexProviderAnnouncementFieldAnnDate, "gross_margin"}}},
		{"empty field", &IndexProviderAnnouncementParams{AnnDate: "20260416", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ProviderAnnouncement(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexProviderAnnouncementInvalidRequestOption(t *testing.T) {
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

	params := &IndexProviderAnnouncementParams{
		AnnDate: "20260416",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ProviderAnnouncement(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexProviderAnnouncementDoesNotPaginate(t *testing.T) {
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

	if _, err := api.ProviderAnnouncement(context.Background(), &IndexProviderAnnouncementParams{
		AnnDate: "20260416",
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

func TestIndexProviderAnnouncementDecodeError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date"],"items":[["600000.SH",123]]}}`))
	})

	items, err := api.ProviderAnnouncement(context.Background(), &IndexProviderAnnouncementParams{
		AnnDate: "20260416",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestIndexProviderAnnouncementParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params IndexProviderAnnouncementParams
		want   string
	}{
		{
			name: "every parameter",
			params: IndexProviderAnnouncementParams{
				AnnDate:   "20260416",
				StartDate: "20260101",
				EndDate:   "20260416",
				Src:       IndexProviderAnnouncementSrcCSI,
			},
			want: `{"ann_date":"20260416","start_date":"20260101","end_date":"20260416","src":"中证指数"}`,
		},
		{
			name:   "no parameter",
			params: IndexProviderAnnouncementParams{},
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
