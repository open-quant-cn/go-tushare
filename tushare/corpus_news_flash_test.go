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

func TestNewsFlash(t *testing.T) {
	var body map[string]any

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["datetime","content","title","channels"],"items":[["datetime","content","title","channels"]]}}`))
	})

	items, err := api.NewsFlash(context.Background(), &NewsFlashParams{
		StartDate: "2025-01-02 09:00:00",
		EndDate:   "2025-01-02 19:00:00",
		Src:       NewsFlashSrcSina,
		Fields: []string{
			NewsFlashFieldDatetime,
			NewsFlashFieldContent,
			NewsFlashFieldTitle,
			NewsFlashFieldChannels,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "news" {
		t.Fatalf("expected api_name %q, got %v", "news", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "datetime,content,title,channels" {
		t.Fatalf("expected fields %q, got %v", "datetime,content,title,channels", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"start_date": "2025-01-02 09:00:00",
		"end_date":   "2025-01-02 19:00:00",
		"src":        "sina",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &NewsFlashItem{
		Datetime: "datetime",
		Content:  "content",
		Title:    "title",
		Channels: "channels",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestNewsFlashParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params NewsFlashParams
		want   string
	}{
		{
			name: "every parameter",
			params: NewsFlashParams{
				StartDate: "2025-01-02 09:00:00",
				EndDate:   "2025-01-02 19:00:00",
				Src:       NewsFlashSrcSina,
			},
			want: `{"start_date":"2025-01-02 09:00:00","end_date":"2025-01-02 19:00:00","src":"sina"}`,
		},
		{
			name:   "no parameter",
			params: NewsFlashParams{},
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

func TestNewsFlashInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *NewsFlashParams
	}{
		{
			name: "missing start_date",
			params: &NewsFlashParams{
				StartDate: "",
				EndDate:   "2025-01-02 19:00:00",
				Src:       NewsFlashSrcSina,
			},
		},
		{
			name: "start_date without a time",
			params: &NewsFlashParams{
				StartDate: "2025-01-02",
				EndDate:   "2025-01-02 19:00:00",
				Src:       NewsFlashSrcSina,
			},
		},
		{
			name: "start_date out of the calendar",
			params: &NewsFlashParams{
				StartDate: "2025-13-02 09:00:00",
				EndDate:   "2025-01-02 19:00:00",
				Src:       NewsFlashSrcSina,
			},
		},
		{
			name: "missing end_date",
			params: &NewsFlashParams{
				StartDate: "2025-01-02 09:00:00",
				EndDate:   "",
				Src:       NewsFlashSrcSina,
			},
		},
		{
			name: "end_date without a time",
			params: &NewsFlashParams{
				StartDate: "2025-01-02 09:00:00",
				EndDate:   "2025-01-02",
				Src:       NewsFlashSrcSina,
			},
		},
		{
			name: "end_date out of the calendar",
			params: &NewsFlashParams{
				StartDate: "2025-01-02 09:00:00",
				EndDate:   "2025-13-02 09:00:00",
				Src:       NewsFlashSrcSina,
			},
		},
		{
			name: "missing src",
			params: &NewsFlashParams{
				StartDate: "2025-01-02 09:00:00",
				EndDate:   "2025-01-02 19:00:00",
				Src:       "",
			},
		},
		{
			name: "invalid src",
			params: &NewsFlashParams{
				StartDate: "2025-01-02 09:00:00",
				EndDate:   "2025-01-02 19:00:00",
				Src:       "XXXX",
			},
		},
		{
			name: "unknown field",
			params: &NewsFlashParams{
				StartDate: "2025-01-02 09:00:00",
				EndDate:   "2025-01-02 19:00:00",
				Src:       NewsFlashSrcSina,
				Fields: []string{
					NewsFlashFieldDatetime,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &NewsFlashParams{
				StartDate: "2025-01-02 09:00:00",
				EndDate:   "2025-01-02 19:00:00",
				Src:       NewsFlashSrcSina,
				Fields:    []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.NewsFlash(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestNewsFlashAPIError(t *testing.T) {
	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.NewsFlash(context.Background(), &NewsFlashParams{
		StartDate: "2025-01-02 09:00:00",
		EndDate:   "2025-01-02 19:00:00",
		Src:       NewsFlashSrcSina,
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestNewsFlashWithoutData(t *testing.T) {
	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.NewsFlash(context.Background(), &NewsFlashParams{
		StartDate: "2025-01-02 09:00:00",
		EndDate:   "2025-01-02 19:00:00",
		Src:       NewsFlashSrcSina,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestNewsFlashDecodeError(t *testing.T) {
	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["datetime","content","title","channels"],"items":[[1,"content","title","channels"]]}}`))
	})

	items, err := api.NewsFlash(context.Background(), &NewsFlashParams{
		StartDate: "2025-01-02 09:00:00",
		EndDate:   "2025-01-02 19:00:00",
		Src:       NewsFlashSrcSina,
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestNewsFlashDoesNotPaginate(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["datetime"],"items":[["datetime"]],"has_more":true}}`))
	})

	if _, err := api.NewsFlash(context.Background(), &NewsFlashParams{
		StartDate: "2025-01-02 09:00:00",
		EndDate:   "2025-01-02 19:00:00",
		Src:       NewsFlashSrcSina,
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

func TestNewsFlashInvalidRequestOption(t *testing.T) {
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

	params := &NewsFlashParams{
		StartDate: "2025-01-02 09:00:00",
		EndDate:   "2025-01-02 19:00:00",
		Src:       NewsFlashSrcSina,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.NewsFlash(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestNewsFlashNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.NewsFlash(context.Background(), nil); err == nil {
		t.Fatal("expected an error")
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}
