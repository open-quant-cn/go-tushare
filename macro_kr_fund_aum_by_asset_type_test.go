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

func TestKRFundAUMByAssetType(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","equity","hybrid_equity","hybrid_bond","bond"],"items":[["20261030",3167427.0,120804.0,354875.0,2201781.0],["20260930",3432203.0,119208.0,354029.0,2139010.0]]}}`))
	})

	items, err := api.KRFundAUMByAssetType(context.Background(), &KRFundAUMByAssetTypeParams{
		TradeDate: "20261030",
		Fields: []string{
			KRFundAUMByAssetTypeFieldTradeDate,
			KRFundAUMByAssetTypeFieldEquity,
			KRFundAUMByAssetTypeFieldHybridEquity,
			KRFundAUMByAssetTypeFieldHybridBond,
			KRFundAUMByAssetTypeFieldBond,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fund_aum_type_kofia" {
		t.Fatalf("expected api_name %q, got %v", "fund_aum_type_kofia", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,equity,hybrid_equity,hybrid_bond,bond" {
		t.Fatalf("expected fields %q, got %v", "trade_date,equity,hybrid_equity,hybrid_bond,bond", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20261030" {
		t.Fatalf("expected trade_date %q, got %v", "20261030", got)
	}

	if _, ok := params["start_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20261030" {
		t.Errorf("expected trade_date %q, got %q", "20261030", first.TradeDate)
	}
	if first.Equity != 3167427.0 {
		t.Errorf("expected equity %v, got %v", 3167427.0, first.Equity)
	}
	if first.HybridEquity != 120804.0 {
		t.Errorf("expected hybrid_equity %v, got %v", 120804.0, first.HybridEquity)
	}
	if first.HybridBond != 354875.0 {
		t.Errorf("expected hybrid_bond %v, got %v", 354875.0, first.HybridBond)
	}
	if first.Bond != 2201781.0 {
		t.Errorf("expected bond %v, got %v", 2201781.0, first.Bond)
	}

	second := items[1]
	if second.TradeDate != "20260930" {
		t.Errorf("expected trade_date %q, got %q", "20260930", second.TradeDate)
	}
	if second.Equity != 3432203.0 {
		t.Errorf("expected equity %v, got %v", 3432203.0, second.Equity)
	}
	if second.HybridEquity != 119208.0 {
		t.Errorf("expected hybrid_equity %v, got %v", 119208.0, second.HybridEquity)
	}
	if second.HybridBond != 354029.0 {
		t.Errorf("expected hybrid_bond %v, got %v", 354029.0, second.HybridBond)
	}
	if second.Bond != 2139010.0 {
		t.Errorf("expected bond %v, got %v", 2139010.0, second.Bond)
	}
}

func TestKRFundAUMByAssetTypeAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","equity","hybrid_equity","hybrid_bond","bond","fund_of_funds","short_term_finance","derivatives","real_estate","special_asset","hybrid_asset","total"],"items":[["trade_date",2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5]]}}`))
	})

	items, err := api.KRFundAUMByAssetType(context.Background(), &KRFundAUMByAssetTypeParams{
		TradeDate: "20261030",
		Fields:    krFundAUMByAssetTypeFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,equity,hybrid_equity,hybrid_bond,bond,fund_of_funds,short_term_finance,derivatives,real_estate,special_asset,hybrid_asset,total"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &KRFundAUMByAssetTypeItem{
		TradeDate:        "trade_date",
		Equity:           2.5,
		HybridEquity:     3.5,
		HybridBond:       4.5,
		Bond:             5.5,
		FundOfFunds:      6.5,
		ShortTermFinance: 7.5,
		Derivatives:      8.5,
		RealEstate:       9.5,
		SpecialAsset:     10.5,
		HybridAsset:      11.5,
		Total:            12.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestKRFundAUMByAssetTypeAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.KRFundAUMByAssetType(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestKRFundAUMByAssetTypeWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.KRFundAUMByAssetType(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestKRFundAUMByAssetTypeAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.KRFundAUMByAssetType(context.Background(), &KRFundAUMByAssetTypeParams{
		TradeDate: "20261030",
		StartDate: "20260101",
		EndDate:   "20261030",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20261030",
		"start_date": "20260101",
		"end_date":   "20261030",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestKRFundAUMByAssetTypeInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *KRFundAUMByAssetTypeParams
	}{
		{"trade_date with dashes", &KRFundAUMByAssetTypeParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &KRFundAUMByAssetTypeParams{TradeDate: "20180532"}},
		{"start_date with dashes", &KRFundAUMByAssetTypeParams{TradeDate: "20261030", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &KRFundAUMByAssetTypeParams{TradeDate: "20261030", StartDate: "20180532"}},
		{"end_date with dashes", &KRFundAUMByAssetTypeParams{TradeDate: "20261030", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &KRFundAUMByAssetTypeParams{TradeDate: "20261030", EndDate: "20180532"}},
		{"unknown field", &KRFundAUMByAssetTypeParams{TradeDate: "20261030", Fields: []string{KRFundAUMByAssetTypeFieldTradeDate, "gross_margin"}}},
		{"empty field", &KRFundAUMByAssetTypeParams{TradeDate: "20261030", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.KRFundAUMByAssetType(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestKRFundAUMByAssetTypeInvalidRequestOption(t *testing.T) {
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

	params := &KRFundAUMByAssetTypeParams{
		TradeDate: "20261030",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.KRFundAUMByAssetType(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestKRFundAUMByAssetTypeDoesNotPaginate(t *testing.T) {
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

	if _, err := api.KRFundAUMByAssetType(context.Background(), &KRFundAUMByAssetTypeParams{
		TradeDate: "20261030",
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

func TestKRFundAUMByAssetTypeDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","equity"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.KRFundAUMByAssetType(context.Background(), &KRFundAUMByAssetTypeParams{
		TradeDate: "20261030",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestKRFundAUMByAssetTypeParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params KRFundAUMByAssetTypeParams
		want   string
	}{
		{
			name: "every parameter",
			params: KRFundAUMByAssetTypeParams{
				TradeDate: "20261030",
				StartDate: "20260101",
				EndDate:   "20261030",
			},
			want: `{"trade_date":"20261030","start_date":"20260101","end_date":"20261030"}`,
		},
		{
			name:   "no parameter",
			params: KRFundAUMByAssetTypeParams{},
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
