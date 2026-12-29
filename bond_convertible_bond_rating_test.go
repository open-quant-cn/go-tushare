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

func TestConvertibleBondRating(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","rating_date","rating_com_name","rating","rating_outlook"],"items":[["128119.SZ","20260402","20260330","联合资信评估股份有限公司","BB+",""],["128119.SZ","20250627","20250626","联合资信评估股份有限公司","A+","列入评级观察名单"]]}}`))
	})

	items, err := api.ConvertibleBondRating(context.Background(), &ConvertibleBondRatingParams{
		TSCode: "128119.SZ",
		Fields: []string{
			ConvertibleBondRatingFieldTSCode,
			ConvertibleBondRatingFieldAnnDate,
			ConvertibleBondRatingFieldRatingDate,
			ConvertibleBondRatingFieldRatingComName,
			ConvertibleBondRatingFieldRating,
			ConvertibleBondRatingFieldRatingOutlook,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "cb_rating" {
		t.Fatalf("expected api_name %q, got %v", "cb_rating", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,ann_date,rating_date,rating_com_name,rating,rating_outlook" {
		t.Fatalf("expected fields %q, got %v", "ts_code,ann_date,rating_date,rating_com_name,rating,rating_outlook", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "128119.SZ" {
		t.Fatalf("expected ts_code %q, got %v", "128119.SZ", got)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "128119.SZ" {
		t.Errorf("expected ts_code %q, got %q", "128119.SZ", first.TSCode)
	}
	if first.AnnDate != "20260402" {
		t.Errorf("expected ann_date %q, got %q", "20260402", first.AnnDate)
	}
	if first.RatingDate != "20260330" {
		t.Errorf("expected rating_date %q, got %q", "20260330", first.RatingDate)
	}
	if first.RatingComName != "联合资信评估股份有限公司" {
		t.Errorf("expected rating_com_name %q, got %q", "联合资信评估股份有限公司", first.RatingComName)
	}
	if first.Rating != "BB+" {
		t.Errorf("expected rating %q, got %q", "BB+", first.Rating)
	}
	if first.RatingOutlook != "" {
		t.Errorf("expected rating_outlook %q, got %q", "", first.RatingOutlook)
	}

	second := items[1]
	if second.TSCode != "128119.SZ" {
		t.Errorf("expected ts_code %q, got %q", "128119.SZ", second.TSCode)
	}
	if second.AnnDate != "20250627" {
		t.Errorf("expected ann_date %q, got %q", "20250627", second.AnnDate)
	}
	if second.RatingDate != "20250626" {
		t.Errorf("expected rating_date %q, got %q", "20250626", second.RatingDate)
	}
	if second.RatingComName != "联合资信评估股份有限公司" {
		t.Errorf("expected rating_com_name %q, got %q", "联合资信评估股份有限公司", second.RatingComName)
	}
	if second.Rating != "A+" {
		t.Errorf("expected rating %q, got %q", "A+", second.Rating)
	}
	if second.RatingOutlook != "列入评级观察名单" {
		t.Errorf("expected rating_outlook %q, got %q", "列入评级观察名单", second.RatingOutlook)
	}
}

func TestConvertibleBondRatingAllFields(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","rating_date","rating_com_name","rating_way","rating_type","rating","rating_outlook"],"items":[["ts_code","ann_date","rating_date","rating_com_name","rating_way","rating_type","rating","rating_outlook"]]}}`))
	})

	items, err := api.ConvertibleBondRating(context.Background(), &ConvertibleBondRatingParams{
		TSCode: "128119.SZ",
		Fields: convertibleBondRatingFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,ann_date,rating_date,rating_com_name,rating_way,rating_type,rating,rating_outlook"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &ConvertibleBondRatingItem{
		TSCode:        "ts_code",
		AnnDate:       "ann_date",
		RatingDate:    "rating_date",
		RatingComName: "rating_com_name",
		RatingWay:     "rating_way",
		RatingType:    "rating_type",
		Rating:        "rating",
		RatingOutlook: "rating_outlook",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestConvertibleBondRatingAPIError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ConvertibleBondRating(context.Background(), &ConvertibleBondRatingParams{
		TSCode: "128119.SZ",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestConvertibleBondRatingWithoutData(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ConvertibleBondRating(context.Background(), &ConvertibleBondRatingParams{
		TSCode: "128119.SZ",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestConvertibleBondRatingAllParams(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ConvertibleBondRating(context.Background(), &ConvertibleBondRatingParams{
		TSCode: "128119.SZ",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code": "128119.SZ",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestConvertibleBondRatingInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *ConvertibleBondRatingParams
	}{
		{"no parameter", nil},
		{"missing ts_code", &ConvertibleBondRatingParams{}},
		{"ts_code without suffix", &ConvertibleBondRatingParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &ConvertibleBondRatingParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &ConvertibleBondRatingParams{TSCode: "600000.SH, 600036.SH"}},
		{"unknown field", &ConvertibleBondRatingParams{TSCode: "128119.SZ", Fields: []string{ConvertibleBondRatingFieldTSCode, "gross_margin"}}},
		{"empty field", &ConvertibleBondRatingParams{TSCode: "128119.SZ", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ConvertibleBondRating(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestConvertibleBondRatingInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &ConvertibleBondRatingParams{
		TSCode: "128119.SZ",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ConvertibleBondRating(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestConvertibleBondRatingDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.ConvertibleBondRating(context.Background(), &ConvertibleBondRatingParams{
		TSCode: "128119.SZ",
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

func TestConvertibleBondRatingDecodeError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date"],"items":[["600000.SH",123]]}}`))
	})

	items, err := api.ConvertibleBondRating(context.Background(), &ConvertibleBondRatingParams{
		TSCode: "128119.SZ",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestConvertibleBondRatingParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params ConvertibleBondRatingParams
		want   string
	}{
		{
			name: "every parameter",
			params: ConvertibleBondRatingParams{
				TSCode: "128119.SZ",
			},
			want: `{"ts_code":"128119.SZ"}`,
		},
		{
			name:   "no parameter",
			params: ConvertibleBondRatingParams{},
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
