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

func TestStockSharePledgeDetail(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","holder_name","pledge_amount","is_buyback"],"items":[["600000.SH","20180502","富德生命人寿保险股份有限公司",1218.75,"1"],["600000.SH","20180830","上海国鑫投资发展有限公司",1234.56,"0"]]}}`))
	})

	items, err := api.SharePledgeDetail(context.Background(), &StockSharePledgeDetailParams{
		Fields: []string{
			StockSharePledgeDetailFieldTSCode,
			StockSharePledgeDetailFieldAnnDate,
			StockSharePledgeDetailFieldHolderName,
			StockSharePledgeDetailFieldPledgeAmount,
			StockSharePledgeDetailFieldIsBuyback,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "pledge_detail" {
		t.Fatalf("expected api_name %q, got %v", "pledge_detail", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,ann_date,holder_name,pledge_amount,is_buyback" {
		t.Fatalf("expected fields %q, got %v", "ts_code,ann_date,holder_name,pledge_amount,is_buyback", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", first.TSCode)
	}
	if first.AnnDate != "20180502" {
		t.Errorf("expected ann_date %q, got %q", "20180502", first.AnnDate)
	}
	if first.HolderName != "富德生命人寿保险股份有限公司" {
		t.Errorf("expected holder_name %q, got %q", "富德生命人寿保险股份有限公司", first.HolderName)
	}
	if first.PledgeAmount != 1218.75 {
		t.Errorf("expected pledge_amount %v, got %v", 1218.75, first.PledgeAmount)
	}
	if first.IsBuyback != "1" {
		t.Errorf("expected is_buyback %q, got %q", "1", first.IsBuyback)
	}

	second := items[1]
	if second.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", second.TSCode)
	}
	if second.AnnDate != "20180830" {
		t.Errorf("expected ann_date %q, got %q", "20180830", second.AnnDate)
	}
	if second.HolderName != "上海国鑫投资发展有限公司" {
		t.Errorf("expected holder_name %q, got %q", "上海国鑫投资发展有限公司", second.HolderName)
	}
	if second.PledgeAmount != 1234.56 {
		t.Errorf("expected pledge_amount %v, got %v", 1234.56, second.PledgeAmount)
	}
	if second.IsBuyback != "0" {
		t.Errorf("expected is_buyback %q, got %q", "0", second.IsBuyback)
	}
}

func TestStockSharePledgeDetailAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","holder_name","pledge_amount","start_date","end_date","is_release","release_date","pledgor","holding_amount","pledged_amount","p_total_ratio","h_total_ratio","is_buyback"],"items":[["ts_code","ann_date","holder_name",4.5,"start_date","end_date","is_release","release_date","pledgor",10.5,11.5,12.5,13.5,"is_buyback"]]}}`))
	})

	items, err := api.SharePledgeDetail(context.Background(), &StockSharePledgeDetailParams{
		Fields: StockSharePledgeDetailFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,ann_date,holder_name,pledge_amount,start_date,end_date,is_release,release_date,pledgor,holding_amount,pledged_amount,p_total_ratio,h_total_ratio,is_buyback"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockSharePledgeDetailItem{
		TSCode:        "ts_code",
		AnnDate:       "ann_date",
		HolderName:    "holder_name",
		PledgeAmount:  4.5,
		StartDate:     "start_date",
		EndDate:       "end_date",
		IsRelease:     "is_release",
		ReleaseDate:   "release_date",
		Pledgor:       "pledgor",
		HoldingAmount: 10.5,
		PledgedAmount: 11.5,
		PTotalRatio:   12.5,
		HTotalRatio:   13.5,
		IsBuyback:     "is_buyback",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockSharePledgeDetailAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.SharePledgeDetail(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockSharePledgeDetailWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.SharePledgeDetail(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockSharePledgeDetailAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.SharePledgeDetail(context.Background(), &StockSharePledgeDetailParams{
		TSCode:    "600000.SH",
		AnnDate:   "20180502",
		StartDate: "20180101",
		EndDate:   "20180730",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "600000.SH",
		"ann_date":   "20180502",
		"start_date": "20180101",
		"end_date":   "20180730",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockSharePledgeDetailInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockSharePledgeDetailParams
	}{
		{"ts_code without suffix", &StockSharePledgeDetailParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockSharePledgeDetailParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockSharePledgeDetailParams{TSCode: "600000.SH, 600036.SH"}},
		{"ann_date with dashes", &StockSharePledgeDetailParams{AnnDate: "2018-05-02"}},
		{"ann_date out of the calendar", &StockSharePledgeDetailParams{AnnDate: "20180532"}},
		{"start_date with dashes", &StockSharePledgeDetailParams{StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockSharePledgeDetailParams{StartDate: "20180532"}},
		{"end_date with dashes", &StockSharePledgeDetailParams{EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockSharePledgeDetailParams{EndDate: "20180532"}},
		{"unknown field", &StockSharePledgeDetailParams{Fields: []string{StockSharePledgeDetailFieldTSCode, "gross_margin"}}},
		{"empty field", &StockSharePledgeDetailParams{Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SharePledgeDetail(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSharePledgeDetailInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &StockSharePledgeDetailParams{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SharePledgeDetail(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSharePledgeDetailDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.SharePledgeDetail(context.Background(), &StockSharePledgeDetailParams{}, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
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

func TestStockSharePledgeDetailDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","pledge_amount"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.SharePledgeDetail(context.Background(), &StockSharePledgeDetailParams{})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockSharePledgeDetailParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockSharePledgeDetailParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockSharePledgeDetailParams{
				TSCode:    "600000.SH",
				AnnDate:   "20180502",
				StartDate: "20180101",
				EndDate:   "20180730",
			},
			want: `{"ts_code":"600000.SH","ann_date":"20180502","start_date":"20180101","end_date":"20180730"}`,
		},
		{
			name:   "no parameter",
			params: StockSharePledgeDetailParams{},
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
