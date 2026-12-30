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

func TestBondBlockTradeSummary(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","name","price","vol","amount"],"items":[["20210930","152497.SH","20黔西南",75.0,35.0,2625.0],["20210917","136225.SZ","21奥创A",99.98,6.5,649.9]]}}`))
	})

	items, err := api.BondBlockTradeSummary(context.Background(), &BondBlockTradeSummaryParams{
		StartDate: "20210701",
		EndDate:   "20210930",
		Fields: []string{
			BondBlockTradeSummaryFieldTradeDate,
			BondBlockTradeSummaryFieldTSCode,
			BondBlockTradeSummaryFieldName,
			BondBlockTradeSummaryFieldPrice,
			BondBlockTradeSummaryFieldVol,
			BondBlockTradeSummaryFieldAmount,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "bond_blk" {
		t.Fatalf("expected api_name %q, got %v", "bond_blk", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,name,price,vol,amount" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,name,price,vol,amount", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["start_date"]; got != "20210701" {
		t.Fatalf("expected start_date %q, got %v", "20210701", got)
	}

	if got := params["end_date"]; got != "20210930" {
		t.Fatalf("expected end_date %q, got %v", "20210930", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20210930" {
		t.Errorf("expected trade_date %q, got %q", "20210930", first.TradeDate)
	}
	if first.TSCode != "152497.SH" {
		t.Errorf("expected ts_code %q, got %q", "152497.SH", first.TSCode)
	}
	if first.Name != "20黔西南" {
		t.Errorf("expected name %q, got %q", "20黔西南", first.Name)
	}
	if first.Price != 75.0 {
		t.Errorf("expected price %v, got %v", 75.0, first.Price)
	}
	if first.Vol != 35.0 {
		t.Errorf("expected vol %v, got %v", 35.0, first.Vol)
	}
	if first.Amount != 2625.0 {
		t.Errorf("expected amount %v, got %v", 2625.0, first.Amount)
	}

	second := items[1]
	if second.TradeDate != "20210917" {
		t.Errorf("expected trade_date %q, got %q", "20210917", second.TradeDate)
	}
	if second.TSCode != "136225.SZ" {
		t.Errorf("expected ts_code %q, got %q", "136225.SZ", second.TSCode)
	}
	if second.Name != "21奥创A" {
		t.Errorf("expected name %q, got %q", "21奥创A", second.Name)
	}
	if second.Price != 99.98 {
		t.Errorf("expected price %v, got %v", 99.98, second.Price)
	}
	if second.Vol != 6.5 {
		t.Errorf("expected vol %v, got %v", 6.5, second.Vol)
	}
	if second.Amount != 649.9 {
		t.Errorf("expected amount %v, got %v", 649.9, second.Amount)
	}
}

func TestBondBlockTradeSummaryAllFields(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","name","price","vol","amount"],"items":[["trade_date","ts_code","name",4.5,5.5,6.5]]}}`))
	})

	items, err := api.BondBlockTradeSummary(context.Background(), &BondBlockTradeSummaryParams{
		StartDate: "20210701",
		EndDate:   "20210930",
		Fields:    BondBlockTradeSummaryFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,ts_code,name,price,vol,amount"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &BondBlockTradeSummaryItem{
		TradeDate: "trade_date",
		TSCode:    "ts_code",
		Name:      "name",
		Price:     4.5,
		Vol:       5.5,
		Amount:    6.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestBondBlockTradeSummaryAPIError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.BondBlockTradeSummary(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestBondBlockTradeSummaryWithoutData(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.BondBlockTradeSummary(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestBondBlockTradeSummaryAllParams(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.BondBlockTradeSummary(context.Background(), &BondBlockTradeSummaryParams{
		TSCode:    "152497.SH",
		TradeDate: "20210930",
		StartDate: "20210701",
		EndDate:   "20210930",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "152497.SH",
		"trade_date": "20210930",
		"start_date": "20210701",
		"end_date":   "20210930",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestBondBlockTradeSummaryInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *BondBlockTradeSummaryParams
	}{
		{"ts_code without suffix", &BondBlockTradeSummaryParams{StartDate: "20210701", EndDate: "20210930", TSCode: "600000"}},
		{"ts_code with an unknown suffix", &BondBlockTradeSummaryParams{StartDate: "20210701", EndDate: "20210930", TSCode: "600000.HK"}},
		{"ts_code with a space", &BondBlockTradeSummaryParams{StartDate: "20210701", EndDate: "20210930", TSCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &BondBlockTradeSummaryParams{StartDate: "20210701", EndDate: "20210930", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &BondBlockTradeSummaryParams{StartDate: "20210701", EndDate: "20210930", TradeDate: "20180532"}},
		{"start_date with dashes", &BondBlockTradeSummaryParams{EndDate: "20210930", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &BondBlockTradeSummaryParams{EndDate: "20210930", StartDate: "20180532"}},
		{"end_date with dashes", &BondBlockTradeSummaryParams{StartDate: "20210701", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &BondBlockTradeSummaryParams{StartDate: "20210701", EndDate: "20180532"}},
		{"unknown field", &BondBlockTradeSummaryParams{StartDate: "20210701", EndDate: "20210930", Fields: []string{BondBlockTradeSummaryFieldTradeDate, "gross_margin"}}},
		{"empty field", &BondBlockTradeSummaryParams{StartDate: "20210701", EndDate: "20210930", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.BondBlockTradeSummary(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestBondBlockTradeSummaryInvalidRequestOption(t *testing.T) {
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

	params := &BondBlockTradeSummaryParams{
		StartDate: "20210701",
		EndDate:   "20210930",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.BondBlockTradeSummary(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestBondBlockTradeSummaryDoesNotPaginate(t *testing.T) {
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

	if _, err := api.BondBlockTradeSummary(context.Background(), &BondBlockTradeSummaryParams{
		StartDate: "20210701",
		EndDate:   "20210930",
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

func TestBondBlockTradeSummaryDecodeError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","price"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.BondBlockTradeSummary(context.Background(), &BondBlockTradeSummaryParams{
		StartDate: "20210701",
		EndDate:   "20210930",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestBondBlockTradeSummaryParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params BondBlockTradeSummaryParams
		want   string
	}{
		{
			name: "every parameter",
			params: BondBlockTradeSummaryParams{
				TSCode:    "152497.SH",
				TradeDate: "20210930",
				StartDate: "20210701",
				EndDate:   "20210930",
			},
			want: `{"ts_code":"152497.SH","trade_date":"20210930","start_date":"20210701","end_date":"20210930"}`,
		},
		{
			name:   "no parameter",
			params: BondBlockTradeSummaryParams{},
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
