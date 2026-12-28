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

func TestStockShareholdingChange(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","holder_name","in_de","change_vol"],"items":[["600000.SH","20180502","富德生命人寿保险股份有限公司","IN",1218.75],["600000.SH","20180830","上海国鑫投资发展有限公司","DE",1234.56]]}}`))
	})

	items, err := api.ShareholdingChange(context.Background(), &StockShareholdingChangeParams{
		Fields: []string{
			StockShareholdingChangeFieldTSCode,
			StockShareholdingChangeFieldAnnDate,
			StockShareholdingChangeFieldHolderName,
			StockShareholdingChangeFieldInDe,
			StockShareholdingChangeFieldChangeVol,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "stk_holdertrade" {
		t.Fatalf("expected api_name %q, got %v", "stk_holdertrade", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,ann_date,holder_name,in_de,change_vol" {
		t.Fatalf("expected fields %q, got %v", "ts_code,ann_date,holder_name,in_de,change_vol", got)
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
	if first.InDe != "IN" {
		t.Errorf("expected in_de %q, got %q", "IN", first.InDe)
	}
	if first.ChangeVol != 1218.75 {
		t.Errorf("expected change_vol %v, got %v", 1218.75, first.ChangeVol)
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
	if second.InDe != "DE" {
		t.Errorf("expected in_de %q, got %q", "DE", second.InDe)
	}
	if second.ChangeVol != 1234.56 {
		t.Errorf("expected change_vol %v, got %v", 1234.56, second.ChangeVol)
	}
}

func TestStockShareholdingChangeAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","holder_name","holder_type","in_de","change_vol","change_ratio","after_share","after_ratio","avg_price","total_share","begin_date","close_date","cur_stage"],"items":[["ts_code","ann_date","holder_name","holder_type","in_de",6.5,7.5,8.5,9.5,10.5,11.5,"begin_date","close_date","cur_stage"]]}}`))
	})

	items, err := api.ShareholdingChange(context.Background(), &StockShareholdingChangeParams{
		Fields: stockShareholdingChangeFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,ann_date,holder_name,holder_type,in_de,change_vol,change_ratio,after_share,after_ratio,avg_price,total_share,begin_date,close_date,cur_stage"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockShareholdingChangeItem{
		TSCode:      "ts_code",
		AnnDate:     "ann_date",
		HolderName:  "holder_name",
		HolderType:  "holder_type",
		InDe:        "in_de",
		ChangeVol:   6.5,
		ChangeRatio: 7.5,
		AfterShare:  8.5,
		AfterRatio:  9.5,
		AvgPrice:    10.5,
		TotalShare:  11.5,
		BeginDate:   "begin_date",
		CloseDate:   "close_date",
		CurStage:    "cur_stage",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockShareholdingChangeAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ShareholdingChange(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockShareholdingChangeWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ShareholdingChange(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockShareholdingChangeAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ShareholdingChange(context.Background(), &StockShareholdingChangeParams{
		TSCode:     "600000.SH",
		AnnDate:    "20180502",
		StartDate:  "20180101",
		EndDate:    "20180730",
		TradeType:  StockShareholdingChangeTradeTypeIncrease,
		HolderType: StockShareholdingChangeHolderTypeCompany,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":     "600000.SH",
		"ann_date":    "20180502",
		"start_date":  "20180101",
		"end_date":    "20180730",
		"trade_type":  "IN",
		"holder_type": "C",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockShareholdingChangeInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockShareholdingChangeParams
	}{
		{"ts_code without suffix", &StockShareholdingChangeParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockShareholdingChangeParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockShareholdingChangeParams{TSCode: "600000.SH, 600036.SH"}},
		{"ann_date with dashes", &StockShareholdingChangeParams{AnnDate: "2018-05-02"}},
		{"ann_date out of the calendar", &StockShareholdingChangeParams{AnnDate: "20180532"}},
		{"start_date with dashes", &StockShareholdingChangeParams{StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockShareholdingChangeParams{StartDate: "20180532"}},
		{"end_date with dashes", &StockShareholdingChangeParams{EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockShareholdingChangeParams{EndDate: "20180532"}},
		{"unknown trade_type", &StockShareholdingChangeParams{TradeType: "BUY"}},
		{"unknown holder_type", &StockShareholdingChangeParams{HolderType: "X"}},
		{"unknown field", &StockShareholdingChangeParams{Fields: []string{StockShareholdingChangeFieldTSCode, "gross_margin"}}},
		{"empty field", &StockShareholdingChangeParams{Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ShareholdingChange(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockShareholdingChangeInvalidRequestOption(t *testing.T) {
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

	params := &StockShareholdingChangeParams{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ShareholdingChange(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockShareholdingChangeDoesNotPaginate(t *testing.T) {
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

	if _, err := api.ShareholdingChange(context.Background(), &StockShareholdingChangeParams{}, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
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

func TestStockShareholdingChangeDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","change_vol"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.ShareholdingChange(context.Background(), &StockShareholdingChangeParams{})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockShareholdingChangeParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockShareholdingChangeParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockShareholdingChangeParams{
				TSCode:     "600000.SH",
				AnnDate:    "20180502",
				StartDate:  "20180101",
				EndDate:    "20180730",
				TradeType:  StockShareholdingChangeTradeTypeIncrease,
				HolderType: StockShareholdingChangeHolderTypeCompany,
			},
			want: `{"ts_code":"600000.SH","ann_date":"20180502","start_date":"20180101","end_date":"20180730","trade_type":"IN","holder_type":"C"}`,
		},
		{
			name:   "no parameter",
			params: StockShareholdingChangeParams{},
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
