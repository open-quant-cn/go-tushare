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

func TestBondBlockTradeDetail(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","name","price","vol","amount","buy_dp","sell_dp"],"items":[["20210930","149642.SZ","21长城08",100.07,50.0,5003.5,"机构专用","机构专用"],["20210930","149641.SZ","21长城07",100.0,100.0,10000.0,"机构专用","机构专用"]]}}`))
	})

	items, err := api.BondBlockTradeDetail(context.Background(), &BondBlockTradeDetailParams{
		StartDate: "20210701",
		EndDate:   "20210930",
		Fields: []string{
			BondBlockTradeDetailFieldTradeDate,
			BondBlockTradeDetailFieldTSCode,
			BondBlockTradeDetailFieldName,
			BondBlockTradeDetailFieldPrice,
			BondBlockTradeDetailFieldVol,
			BondBlockTradeDetailFieldAmount,
			BondBlockTradeDetailFieldBuyDp,
			BondBlockTradeDetailFieldSellDp,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "bond_blk_detail" {
		t.Fatalf("expected api_name %q, got %v", "bond_blk_detail", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,name,price,vol,amount,buy_dp,sell_dp" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,name,price,vol,amount,buy_dp,sell_dp", got)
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
	if first.TSCode != "149642.SZ" {
		t.Errorf("expected ts_code %q, got %q", "149642.SZ", first.TSCode)
	}
	if first.Name != "21长城08" {
		t.Errorf("expected name %q, got %q", "21长城08", first.Name)
	}
	if first.Price != 100.07 {
		t.Errorf("expected price %v, got %v", 100.07, first.Price)
	}
	if first.Vol != 50.0 {
		t.Errorf("expected vol %v, got %v", 50.0, first.Vol)
	}
	if first.Amount != 5003.5 {
		t.Errorf("expected amount %v, got %v", 5003.5, first.Amount)
	}
	if first.BuyDp != "机构专用" {
		t.Errorf("expected buy_dp %q, got %q", "机构专用", first.BuyDp)
	}
	if first.SellDp != "机构专用" {
		t.Errorf("expected sell_dp %q, got %q", "机构专用", first.SellDp)
	}

	second := items[1]
	if second.TradeDate != "20210930" {
		t.Errorf("expected trade_date %q, got %q", "20210930", second.TradeDate)
	}
	if second.TSCode != "149641.SZ" {
		t.Errorf("expected ts_code %q, got %q", "149641.SZ", second.TSCode)
	}
	if second.Name != "21长城07" {
		t.Errorf("expected name %q, got %q", "21长城07", second.Name)
	}
	if second.Price != 100.0 {
		t.Errorf("expected price %v, got %v", 100.0, second.Price)
	}
	if second.Vol != 100.0 {
		t.Errorf("expected vol %v, got %v", 100.0, second.Vol)
	}
	if second.Amount != 10000.0 {
		t.Errorf("expected amount %v, got %v", 10000.0, second.Amount)
	}
	if second.BuyDp != "机构专用" {
		t.Errorf("expected buy_dp %q, got %q", "机构专用", second.BuyDp)
	}
	if second.SellDp != "机构专用" {
		t.Errorf("expected sell_dp %q, got %q", "机构专用", second.SellDp)
	}
}

func TestBondBlockTradeDetailAllFields(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","name","price","vol","amount","buy_dp","sell_dp"],"items":[["trade_date","ts_code","name",4.5,5.5,6.5,"buy_dp","sell_dp"]]}}`))
	})

	items, err := api.BondBlockTradeDetail(context.Background(), &BondBlockTradeDetailParams{
		StartDate: "20210701",
		EndDate:   "20210930",
		Fields:    bondBlockTradeDetailFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,ts_code,name,price,vol,amount,buy_dp,sell_dp"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &BondBlockTradeDetailItem{
		TradeDate: "trade_date",
		TSCode:    "ts_code",
		Name:      "name",
		Price:     4.5,
		Vol:       5.5,
		Amount:    6.5,
		BuyDp:     "buy_dp",
		SellDp:    "sell_dp",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestBondBlockTradeDetailAPIError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.BondBlockTradeDetail(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestBondBlockTradeDetailWithoutData(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.BondBlockTradeDetail(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestBondBlockTradeDetailAllParams(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.BondBlockTradeDetail(context.Background(), &BondBlockTradeDetailParams{
		TSCode:    "149642.SZ",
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
		"ts_code":    "149642.SZ",
		"trade_date": "20210930",
		"start_date": "20210701",
		"end_date":   "20210930",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestBondBlockTradeDetailInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *BondBlockTradeDetailParams
	}{
		{"ts_code without suffix", &BondBlockTradeDetailParams{StartDate: "20210701", EndDate: "20210930", TSCode: "600000"}},
		{"ts_code with an unknown suffix", &BondBlockTradeDetailParams{StartDate: "20210701", EndDate: "20210930", TSCode: "600000.HK"}},
		{"ts_code with a space", &BondBlockTradeDetailParams{StartDate: "20210701", EndDate: "20210930", TSCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &BondBlockTradeDetailParams{StartDate: "20210701", EndDate: "20210930", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &BondBlockTradeDetailParams{StartDate: "20210701", EndDate: "20210930", TradeDate: "20180532"}},
		{"start_date with dashes", &BondBlockTradeDetailParams{EndDate: "20210930", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &BondBlockTradeDetailParams{EndDate: "20210930", StartDate: "20180532"}},
		{"end_date with dashes", &BondBlockTradeDetailParams{StartDate: "20210701", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &BondBlockTradeDetailParams{StartDate: "20210701", EndDate: "20180532"}},
		{"unknown field", &BondBlockTradeDetailParams{StartDate: "20210701", EndDate: "20210930", Fields: []string{BondBlockTradeDetailFieldTradeDate, "gross_margin"}}},
		{"empty field", &BondBlockTradeDetailParams{StartDate: "20210701", EndDate: "20210930", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.BondBlockTradeDetail(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestBondBlockTradeDetailInvalidRequestOption(t *testing.T) {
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

	params := &BondBlockTradeDetailParams{
		StartDate: "20210701",
		EndDate:   "20210930",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.BondBlockTradeDetail(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestBondBlockTradeDetailDoesNotPaginate(t *testing.T) {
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

	if _, err := api.BondBlockTradeDetail(context.Background(), &BondBlockTradeDetailParams{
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

func TestBondBlockTradeDetailDecodeError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","price"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.BondBlockTradeDetail(context.Background(), &BondBlockTradeDetailParams{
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

func TestBondBlockTradeDetailParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params BondBlockTradeDetailParams
		want   string
	}{
		{
			name: "every parameter",
			params: BondBlockTradeDetailParams{
				TSCode:    "149642.SZ",
				TradeDate: "20210930",
				StartDate: "20210701",
				EndDate:   "20210930",
			},
			want: `{"ts_code":"149642.SZ","trade_date":"20210930","start_date":"20210701","end_date":"20210930"}`,
		},
		{
			name:   "no parameter",
			params: BondBlockTradeDetailParams{},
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
