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

func TestConvertibleBondIssuance(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","issue_size"],"items":[["110072.SH","20200814",33.7],["113600.SH","20200811",5.95]]}}`))
	})

	items, err := api.ConvertibleBondIssuance(context.Background(), &ConvertibleBondIssuanceParams{
		AnnDate: "20200814",
		Fields: []string{
			ConvertibleBondIssuanceFieldTSCode,
			ConvertibleBondIssuanceFieldAnnDate,
			ConvertibleBondIssuanceFieldIssueSize,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "cb_issue" {
		t.Fatalf("expected api_name %q, got %v", "cb_issue", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,ann_date,issue_size" {
		t.Fatalf("expected fields %q, got %v", "ts_code,ann_date,issue_size", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ann_date"]; got != "20200814" {
		t.Fatalf("expected ann_date %q, got %v", "20200814", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "110072.SH" {
		t.Errorf("expected ts_code %q, got %q", "110072.SH", first.TSCode)
	}
	if first.AnnDate != "20200814" {
		t.Errorf("expected ann_date %q, got %q", "20200814", first.AnnDate)
	}
	if first.IssueSize != 33.7 {
		t.Errorf("expected issue_size %v, got %v", 33.7, first.IssueSize)
	}

	second := items[1]
	if second.TSCode != "113600.SH" {
		t.Errorf("expected ts_code %q, got %q", "113600.SH", second.TSCode)
	}
	if second.AnnDate != "20200811" {
		t.Errorf("expected ann_date %q, got %q", "20200811", second.AnnDate)
	}
	if second.IssueSize != 5.95 {
		t.Errorf("expected issue_size %v, got %v", 5.95, second.IssueSize)
	}
}

func TestConvertibleBondIssuanceAllFields(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","res_ann_date","plan_issue_size","issue_size","issue_price","issue_type","issue_cost","onl_code","onl_name","onl_date","onl_size","onl_pch_vol","onl_pch_num","onl_pch_excess","onl_winning_rate","shd_ration_code","shd_ration_name","shd_ration_date","shd_ration_record_date","shd_ration_pay_date","shd_ration_price","shd_ration_ratio","shd_ration_size","shd_ration_vol","shd_ration_num","shd_ration_excess","offl_size","offl_deposit","offl_pch_vol","offl_pch_num","offl_pch_excess","offl_winning_rate","lead_underwriter","lead_underwriter_vol"],"items":[["ts_code","ann_date","res_ann_date",4.5,5.5,6.5,"issue_type",8.5,"onl_code","onl_name","onl_date",12.5,13.5,14,15.5,16.5,"shd_ration_code","shd_ration_name","shd_ration_date","shd_ration_record_date","shd_ration_pay_date",22.5,23.5,24.5,25.5,26,27.5,28.5,29.5,30.5,31,32.5,33.5,"lead_underwriter",35.5]]}}`))
	})

	items, err := api.ConvertibleBondIssuance(context.Background(), &ConvertibleBondIssuanceParams{
		AnnDate: "20200814",
		Fields:  convertibleBondIssuanceFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,ann_date,res_ann_date,plan_issue_size,issue_size,issue_price,issue_type,issue_cost,onl_code,onl_name,onl_date,onl_size,onl_pch_vol,onl_pch_num,onl_pch_excess,onl_winning_rate,shd_ration_code,shd_ration_name,shd_ration_date,shd_ration_record_date,shd_ration_pay_date,shd_ration_price,shd_ration_ratio,shd_ration_size,shd_ration_vol,shd_ration_num,shd_ration_excess,offl_size,offl_deposit,offl_pch_vol,offl_pch_num,offl_pch_excess,offl_winning_rate,lead_underwriter,lead_underwriter_vol"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &ConvertibleBondIssuanceItem{
		TSCode:              "ts_code",
		AnnDate:             "ann_date",
		ResAnnDate:          "res_ann_date",
		PlanIssueSize:       4.5,
		IssueSize:           5.5,
		IssuePrice:          6.5,
		IssueType:           "issue_type",
		IssueCost:           8.5,
		OnlCode:             "onl_code",
		OnlName:             "onl_name",
		OnlDate:             "onl_date",
		OnlSize:             12.5,
		OnlPchVol:           13.5,
		OnlPchNum:           14,
		OnlPchExcess:        15.5,
		OnlWinningRate:      16.5,
		ShdRationCode:       "shd_ration_code",
		ShdRationName:       "shd_ration_name",
		ShdRationDate:       "shd_ration_date",
		ShdRationRecordDate: "shd_ration_record_date",
		ShdRationPayDate:    "shd_ration_pay_date",
		ShdRationPrice:      22.5,
		ShdRationRatio:      23.5,
		ShdRationSize:       24.5,
		ShdRationVol:        25.5,
		ShdRationNum:        26,
		ShdRationExcess:     27.5,
		OfflSize:            28.5,
		OfflDeposit:         29.5,
		OfflPchVol:          30.5,
		OfflPchNum:          31,
		OfflPchExcess:       32.5,
		OfflWinningRate:     33.5,
		LeadUnderwriter:     "lead_underwriter",
		LeadUnderwriterVol:  35.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestConvertibleBondIssuanceAPIError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ConvertibleBondIssuance(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestConvertibleBondIssuanceWithoutData(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ConvertibleBondIssuance(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestConvertibleBondIssuanceAllParams(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ConvertibleBondIssuance(context.Background(), &ConvertibleBondIssuanceParams{
		TSCode:    "110072.SH",
		AnnDate:   "20200814",
		StartDate: "20200101",
		EndDate:   "20200814",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "110072.SH",
		"ann_date":   "20200814",
		"start_date": "20200101",
		"end_date":   "20200814",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestConvertibleBondIssuanceInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *ConvertibleBondIssuanceParams
	}{
		{"ts_code without suffix", &ConvertibleBondIssuanceParams{AnnDate: "20200814", TSCode: "600000"}},
		{"ts_code with an unknown suffix", &ConvertibleBondIssuanceParams{AnnDate: "20200814", TSCode: "600000.HK"}},
		{"ts_code with a space", &ConvertibleBondIssuanceParams{AnnDate: "20200814", TSCode: "600000.SH, 600036.SH"}},
		{"ann_date with dashes", &ConvertibleBondIssuanceParams{AnnDate: "2018-05-02"}},
		{"ann_date out of the calendar", &ConvertibleBondIssuanceParams{AnnDate: "20180532"}},
		{"start_date with dashes", &ConvertibleBondIssuanceParams{AnnDate: "20200814", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &ConvertibleBondIssuanceParams{AnnDate: "20200814", StartDate: "20180532"}},
		{"end_date with dashes", &ConvertibleBondIssuanceParams{AnnDate: "20200814", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &ConvertibleBondIssuanceParams{AnnDate: "20200814", EndDate: "20180532"}},
		{"unknown field", &ConvertibleBondIssuanceParams{AnnDate: "20200814", Fields: []string{ConvertibleBondIssuanceFieldTSCode, "gross_margin"}}},
		{"empty field", &ConvertibleBondIssuanceParams{AnnDate: "20200814", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ConvertibleBondIssuance(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestConvertibleBondIssuanceInvalidRequestOption(t *testing.T) {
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

	params := &ConvertibleBondIssuanceParams{
		AnnDate: "20200814",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ConvertibleBondIssuance(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestConvertibleBondIssuanceDoesNotPaginate(t *testing.T) {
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

	if _, err := api.ConvertibleBondIssuance(context.Background(), &ConvertibleBondIssuanceParams{
		AnnDate: "20200814",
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

func TestConvertibleBondIssuanceDecodeError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","plan_issue_size"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.ConvertibleBondIssuance(context.Background(), &ConvertibleBondIssuanceParams{
		AnnDate: "20200814",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestConvertibleBondIssuanceParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params ConvertibleBondIssuanceParams
		want   string
	}{
		{
			name: "every parameter",
			params: ConvertibleBondIssuanceParams{
				TSCode:    "110072.SH",
				AnnDate:   "20200814",
				StartDate: "20200101",
				EndDate:   "20200814",
			},
			want: `{"ts_code":"110072.SH","ann_date":"20200814","start_date":"20200101","end_date":"20200814"}`,
		},
		{
			name:   "no parameter",
			params: ConvertibleBondIssuanceParams{},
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
