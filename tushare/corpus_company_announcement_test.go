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

func TestCompanyAnnouncement(t *testing.T) {
	var body map[string]any

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ann_date","ts_code","name","title","url","rec_time"],"items":[["ann_date","ts_code","name","title","url","rec_time"]]}}`))
	})

	items, err := api.CompanyAnnouncement(context.Background(), &CompanyAnnouncementParams{
		TSCode:    "600000.SH",
		AnnDate:   "20250102",
		StartDate: "20250102",
		EndDate:   "20250131",
		Fields: []string{
			CompanyAnnouncementFieldAnnDate,
			CompanyAnnouncementFieldTSCode,
			CompanyAnnouncementFieldName,
			CompanyAnnouncementFieldTitle,
			CompanyAnnouncementFieldUrl,
			CompanyAnnouncementFieldRecTime,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "anns_d" {
		t.Fatalf("expected api_name %q, got %v", "anns_d", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ann_date,ts_code,name,title,url,rec_time" {
		t.Fatalf("expected fields %q, got %v", "ann_date,ts_code,name,title,url,rec_time", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"ts_code":    "600000.SH",
		"ann_date":   "20250102",
		"start_date": "20250102",
		"end_date":   "20250131",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &CompanyAnnouncementItem{
		AnnDate: "ann_date",
		TSCode:  "ts_code",
		Name:    "name",
		Title:   "title",
		Url:     "url",
		RecTime: "rec_time",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestCompanyAnnouncementParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params CompanyAnnouncementParams
		want   string
	}{
		{
			name: "every parameter",
			params: CompanyAnnouncementParams{
				TSCode:    "600000.SH",
				AnnDate:   "20250102",
				StartDate: "20250102",
				EndDate:   "20250131",
			},
			want: `{"ts_code":"600000.SH","ann_date":"20250102","start_date":"20250102","end_date":"20250131"}`,
		},
		{
			name:   "no parameter",
			params: CompanyAnnouncementParams{},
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

func TestCompanyAnnouncementInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *CompanyAnnouncementParams
	}{
		{
			name: "ann_date with dashes",
			params: &CompanyAnnouncementParams{
				TSCode:    "600000.SH",
				AnnDate:   "2018-05-02",
				StartDate: "20250102",
				EndDate:   "20250131",
			},
		},
		{
			name: "ann_date out of the calendar",
			params: &CompanyAnnouncementParams{
				TSCode:    "600000.SH",
				AnnDate:   "20180532",
				StartDate: "20250102",
				EndDate:   "20250131",
			},
		},
		{
			name: "start_date with dashes",
			params: &CompanyAnnouncementParams{
				TSCode:    "600000.SH",
				AnnDate:   "20250102",
				StartDate: "2018-05-02",
				EndDate:   "20250131",
			},
		},
		{
			name: "start_date out of the calendar",
			params: &CompanyAnnouncementParams{
				TSCode:    "600000.SH",
				AnnDate:   "20250102",
				StartDate: "20180532",
				EndDate:   "20250131",
			},
		},
		{
			name: "end_date with dashes",
			params: &CompanyAnnouncementParams{
				TSCode:    "600000.SH",
				AnnDate:   "20250102",
				StartDate: "20250102",
				EndDate:   "2018-05-02",
			},
		},
		{
			name: "end_date out of the calendar",
			params: &CompanyAnnouncementParams{
				TSCode:    "600000.SH",
				AnnDate:   "20250102",
				StartDate: "20250102",
				EndDate:   "20180532",
			},
		},
		{
			name: "unknown field",
			params: &CompanyAnnouncementParams{
				TSCode:    "600000.SH",
				AnnDate:   "20250102",
				StartDate: "20250102",
				EndDate:   "20250131",
				Fields: []string{
					CompanyAnnouncementFieldAnnDate,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &CompanyAnnouncementParams{
				TSCode:    "600000.SH",
				AnnDate:   "20250102",
				StartDate: "20250102",
				EndDate:   "20250131",
				Fields:    []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.CompanyAnnouncement(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestCompanyAnnouncementAPIError(t *testing.T) {
	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.CompanyAnnouncement(context.Background(), &CompanyAnnouncementParams{
		TSCode:    "600000.SH",
		AnnDate:   "20250102",
		StartDate: "20250102",
		EndDate:   "20250131",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestCompanyAnnouncementWithoutData(t *testing.T) {
	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.CompanyAnnouncement(context.Background(), &CompanyAnnouncementParams{
		TSCode:    "600000.SH",
		AnnDate:   "20250102",
		StartDate: "20250102",
		EndDate:   "20250131",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestCompanyAnnouncementDecodeError(t *testing.T) {
	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ann_date","ts_code","name","title","url","rec_time"],"items":[[1,"ts_code","name","title","url","rec_time"]]}}`))
	})

	items, err := api.CompanyAnnouncement(context.Background(), &CompanyAnnouncementParams{
		TSCode:    "600000.SH",
		AnnDate:   "20250102",
		StartDate: "20250102",
		EndDate:   "20250131",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestCompanyAnnouncementDoesNotPaginate(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ann_date"],"items":[["ann_date"]],"has_more":true}}`))
	})

	if _, err := api.CompanyAnnouncement(context.Background(), &CompanyAnnouncementParams{
		TSCode:    "600000.SH",
		AnnDate:   "20250102",
		StartDate: "20250102",
		EndDate:   "20250131",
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

func TestCompanyAnnouncementInvalidRequestOption(t *testing.T) {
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

	params := &CompanyAnnouncementParams{
		TSCode:    "600000.SH",
		AnnDate:   "20250102",
		StartDate: "20250102",
		EndDate:   "20250131",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.CompanyAnnouncement(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestCompanyAnnouncementNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.CompanyAnnouncement(context.Background(), nil)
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
