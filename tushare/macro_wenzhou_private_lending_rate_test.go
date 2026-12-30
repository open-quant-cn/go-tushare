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

func TestWenzhouPrivateLendingRate(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["date","comp_rate","center_rate","micro_rate","cm_rate","sdb_rate","om_rate"],"items":[["20180102",15.05,16.58,14.74,15.0,14.43,22.99],["20180103",15.58,14.72,15.59,15.0,14.43,22.99]]}}`))
	})

	items, err := api.WenzhouPrivateLendingRate(context.Background(), &WenzhouPrivateLendingRateParams{
		Date: "20180102",
		Fields: []string{
			WenzhouPrivateLendingRateFieldDate,
			WenzhouPrivateLendingRateFieldCompRate,
			WenzhouPrivateLendingRateFieldCenterRate,
			WenzhouPrivateLendingRateFieldMicroRate,
			WenzhouPrivateLendingRateFieldCmRate,
			WenzhouPrivateLendingRateFieldSdbRate,
			WenzhouPrivateLendingRateFieldOmRate,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "wz_index" {
		t.Fatalf("expected api_name %q, got %v", "wz_index", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "date,comp_rate,center_rate,micro_rate,cm_rate,sdb_rate,om_rate" {
		t.Fatalf("expected fields %q, got %v", "date,comp_rate,center_rate,micro_rate,cm_rate,sdb_rate,om_rate", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["date"]; got != "20180102" {
		t.Fatalf("expected date %q, got %v", "20180102", got)
	}

	if _, ok := params["start_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.Date != "20180102" {
		t.Errorf("expected date %q, got %q", "20180102", first.Date)
	}
	if first.CompRate != 15.05 {
		t.Errorf("expected comp_rate %v, got %v", 15.05, first.CompRate)
	}
	if first.CenterRate != 16.58 {
		t.Errorf("expected center_rate %v, got %v", 16.58, first.CenterRate)
	}
	if first.MicroRate != 14.74 {
		t.Errorf("expected micro_rate %v, got %v", 14.74, first.MicroRate)
	}
	if first.CmRate != 15.0 {
		t.Errorf("expected cm_rate %v, got %v", 15.0, first.CmRate)
	}
	if first.SdbRate != 14.43 {
		t.Errorf("expected sdb_rate %v, got %v", 14.43, first.SdbRate)
	}
	if first.OmRate != 22.99 {
		t.Errorf("expected om_rate %v, got %v", 22.99, first.OmRate)
	}

	second := items[1]
	if second.Date != "20180103" {
		t.Errorf("expected date %q, got %q", "20180103", second.Date)
	}
	if second.CompRate != 15.58 {
		t.Errorf("expected comp_rate %v, got %v", 15.58, second.CompRate)
	}
	if second.CenterRate != 14.72 {
		t.Errorf("expected center_rate %v, got %v", 14.72, second.CenterRate)
	}
	if second.MicroRate != 15.59 {
		t.Errorf("expected micro_rate %v, got %v", 15.59, second.MicroRate)
	}
	if second.CmRate != 15.0 {
		t.Errorf("expected cm_rate %v, got %v", 15.0, second.CmRate)
	}
	if second.SdbRate != 14.43 {
		t.Errorf("expected sdb_rate %v, got %v", 14.43, second.SdbRate)
	}
	if second.OmRate != 22.99 {
		t.Errorf("expected om_rate %v, got %v", 22.99, second.OmRate)
	}
}

func TestWenzhouPrivateLendingRateAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["date","comp_rate","center_rate","micro_rate","cm_rate","sdb_rate","om_rate","aa_rate","m1_rate","m3_rate","m6_rate","m12_rate","long_rate"],"items":[["date",2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5]]}}`))
	})

	items, err := api.WenzhouPrivateLendingRate(context.Background(), &WenzhouPrivateLendingRateParams{
		Date:   "20180102",
		Fields: WenzhouPrivateLendingRateFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "date,comp_rate,center_rate,micro_rate,cm_rate,sdb_rate,om_rate,aa_rate,m1_rate,m3_rate,m6_rate,m12_rate,long_rate"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &WenzhouPrivateLendingRateItem{
		Date:       "date",
		CompRate:   2.5,
		CenterRate: 3.5,
		MicroRate:  4.5,
		CmRate:     5.5,
		SdbRate:    6.5,
		OmRate:     7.5,
		AaRate:     8.5,
		M1Rate:     9.5,
		M3Rate:     10.5,
		M6Rate:     11.5,
		M12Rate:    12.5,
		LongRate:   13.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestWenzhouPrivateLendingRateAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.WenzhouPrivateLendingRate(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestWenzhouPrivateLendingRateWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.WenzhouPrivateLendingRate(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestWenzhouPrivateLendingRateAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.WenzhouPrivateLendingRate(context.Background(), &WenzhouPrivateLendingRateParams{
		Date:      "20180102",
		StartDate: "20180101",
		EndDate:   "20180131",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"date":       "20180102",
		"start_date": "20180101",
		"end_date":   "20180131",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestWenzhouPrivateLendingRateInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *WenzhouPrivateLendingRateParams
	}{
		{"date with dashes", &WenzhouPrivateLendingRateParams{Date: "2018-05-02"}},
		{"date out of the calendar", &WenzhouPrivateLendingRateParams{Date: "20180532"}},
		{"start_date with dashes", &WenzhouPrivateLendingRateParams{Date: "20180102", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &WenzhouPrivateLendingRateParams{Date: "20180102", StartDate: "20180532"}},
		{"end_date with dashes", &WenzhouPrivateLendingRateParams{Date: "20180102", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &WenzhouPrivateLendingRateParams{Date: "20180102", EndDate: "20180532"}},
		{"unknown field", &WenzhouPrivateLendingRateParams{Date: "20180102", Fields: []string{WenzhouPrivateLendingRateFieldDate, "gross_margin"}}},
		{"empty field", &WenzhouPrivateLendingRateParams{Date: "20180102", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.WenzhouPrivateLendingRate(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestWenzhouPrivateLendingRateInvalidRequestOption(t *testing.T) {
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

	params := &WenzhouPrivateLendingRateParams{
		Date: "20180102",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.WenzhouPrivateLendingRate(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestWenzhouPrivateLendingRateDoesNotPaginate(t *testing.T) {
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

	if _, err := api.WenzhouPrivateLendingRate(context.Background(), &WenzhouPrivateLendingRateParams{
		Date: "20180102",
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

func TestWenzhouPrivateLendingRateDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","comp_rate"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.WenzhouPrivateLendingRate(context.Background(), &WenzhouPrivateLendingRateParams{
		Date: "20180102",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestWenzhouPrivateLendingRateParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params WenzhouPrivateLendingRateParams
		want   string
	}{
		{
			name: "every parameter",
			params: WenzhouPrivateLendingRateParams{
				Date:      "20180102",
				StartDate: "20180101",
				EndDate:   "20180131",
			},
			want: `{"date":"20180102","start_date":"20180101","end_date":"20180131"}`,
		},
		{
			name:   "no parameter",
			params: WenzhouPrivateLendingRateParams{},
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
