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

func TestFinTechAward(t *testing.T) {
	var body map[string]any

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["seq_no","lead_org","award_grade"],"items":[[1,"中国工商银行股份有限公司","特等奖"],[2,"招商银行股份有限公司","一等奖"]]}}`))
	})

	items, err := api.FinTechAward(context.Background(), &FinTechAwardParams{
		Year: "2025",
		Fields: []string{
			FinTechAwardFieldSeqNo,
			FinTechAwardFieldLeadOrg,
			FinTechAwardFieldAwardGrade,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fintech_award" {
		t.Fatalf("expected api_name %q, got %v", "fintech_award", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "seq_no,lead_org,award_grade" {
		t.Fatalf("expected fields %q, got %v", "seq_no,lead_org,award_grade", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["year"]; got != "2025" {
		t.Fatalf("expected year %q, got %v", "2025", got)
	}

	if _, ok := params["org"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.SeqNo != 1 {
		t.Errorf("expected seq_no %v, got %v", 1, first.SeqNo)
	}
	if first.LeadOrg != "中国工商银行股份有限公司" {
		t.Errorf("expected lead_org %q, got %q", "中国工商银行股份有限公司", first.LeadOrg)
	}
	if first.AwardGrade != "特等奖" {
		t.Errorf("expected award_grade %q, got %q", "特等奖", first.AwardGrade)
	}

	second := items[1]
	if second.SeqNo != 2 {
		t.Errorf("expected seq_no %v, got %v", 2, second.SeqNo)
	}
	if second.LeadOrg != "招商银行股份有限公司" {
		t.Errorf("expected lead_org %q, got %q", "招商银行股份有限公司", second.LeadOrg)
	}
	if second.AwardGrade != "一等奖" {
		t.Errorf("expected award_grade %q, got %q", "一等奖", second.AwardGrade)
	}
}

func TestFinTechAwardAllFields(t *testing.T) {
	var body map[string]any

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["year","seq_no","project_name","lead_org","participant_org","contributors","award_grade"],"items":[["year",2,"project_name","lead_org","participant_org","contributors","award_grade"]]}}`))
	})

	items, err := api.FinTechAward(context.Background(), &FinTechAwardParams{
		Year:   "2025",
		Fields: finTechAwardFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "year,seq_no,project_name,lead_org,participant_org,contributors,award_grade"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FinTechAwardItem{
		Year:           "year",
		SeqNo:          2,
		ProjectName:    "project_name",
		LeadOrg:        "lead_org",
		ParticipantOrg: "participant_org",
		Contributors:   "contributors",
		AwardGrade:     "award_grade",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFinTechAwardAPIError(t *testing.T) {
	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.FinTechAward(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFinTechAwardWithoutData(t *testing.T) {
	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FinTechAward(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFinTechAwardAllParams(t *testing.T) {
	var body map[string]any

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.FinTechAward(context.Background(), &FinTechAwardParams{
		Year:      "2025",
		Org:       "中国工商银行股份有限公司",
		StartYear: "2020",
		EndYear:   "2025",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"year":       "2025",
		"org":        "中国工商银行股份有限公司",
		"start_year": "2020",
		"end_year":   "2025",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestFinTechAwardInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FinTechAwardParams
	}{
		{"year with dashes", &FinTechAwardParams{Year: "2025-01"}},
		{"year with a month", &FinTechAwardParams{Year: "202501"}},
		{"year too short", &FinTechAwardParams{Year: "202"}},
		{"year not a number", &FinTechAwardParams{Year: "abcd"}},
		{"start_year with dashes", &FinTechAwardParams{Year: "2025", StartYear: "2025-01"}},
		{"start_year with a month", &FinTechAwardParams{Year: "2025", StartYear: "202501"}},
		{"start_year too short", &FinTechAwardParams{Year: "2025", StartYear: "202"}},
		{"start_year not a number", &FinTechAwardParams{Year: "2025", StartYear: "abcd"}},
		{"end_year with dashes", &FinTechAwardParams{Year: "2025", EndYear: "2025-01"}},
		{"end_year with a month", &FinTechAwardParams{Year: "2025", EndYear: "202501"}},
		{"end_year too short", &FinTechAwardParams{Year: "2025", EndYear: "202"}},
		{"end_year not a number", &FinTechAwardParams{Year: "2025", EndYear: "abcd"}},
		{"unknown field", &FinTechAwardParams{Year: "2025", Fields: []string{FinTechAwardFieldYear, "gross_margin"}}},
		{"empty field", &FinTechAwardParams{Year: "2025", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FinTechAward(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFinTechAwardInvalidRequestOption(t *testing.T) {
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

	params := &FinTechAwardParams{
		Year: "2025",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FinTechAward(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFinTechAwardDoesNotPaginate(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["600000.SH"]],"has_more":true}}`))
	})

	if _, err := api.FinTechAward(context.Background(), &FinTechAwardParams{
		Year: "2025",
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

func TestFinTechAwardDecodeError(t *testing.T) {
	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","seq_no"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.FinTechAward(context.Background(), &FinTechAwardParams{
		Year: "2025",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFinTechAwardParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FinTechAwardParams
		want   string
	}{
		{
			name: "every parameter",
			params: FinTechAwardParams{
				Year:      "2025",
				Org:       "中国工商银行股份有限公司",
				StartYear: "2020",
				EndYear:   "2025",
			},
			want: `{"year":"2025","org":"中国工商银行股份有限公司","start_year":"2020","end_year":"2025"}`,
		},
		{
			name:   "no parameter",
			params: FinTechAwardParams{},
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
