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

func TestIndexMarketDailyTradingSummary(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","ts_name","com_count","total_share","float_share","total_mv","float_mv","amount","vol","trans_count","pe","tr","exchange"],"items":[["20200320","SZ_GME","创业板",802,4124.04,3159.24,66494.71,44955.24,1475.76,99.65,830,50.37,0.0,"SZ"],["20200320","SZ_MARKET","深圳市场",2220,21657.12,17674.9,236813.99,184009.16,4363.01,0.0,0,25.46,2.18,"SZ"]]}}`))
	})

	items, err := api.MarketDailyTradingSummary(context.Background(), &IndexMarketDailyTradingSummaryParams{
		TradeDate: "20200320",
		Exchange:  "SZ",
		Fields: []string{
			IndexMarketDailyTradingSummaryFieldTradeDate,
			IndexMarketDailyTradingSummaryFieldTSCode,
			IndexMarketDailyTradingSummaryFieldTSName,
			IndexMarketDailyTradingSummaryFieldComCount,
			IndexMarketDailyTradingSummaryFieldTotalShare,
			IndexMarketDailyTradingSummaryFieldFloatShare,
			IndexMarketDailyTradingSummaryFieldTotalMV,
			IndexMarketDailyTradingSummaryFieldFloatMV,
			IndexMarketDailyTradingSummaryFieldAmount,
			IndexMarketDailyTradingSummaryFieldVol,
			IndexMarketDailyTradingSummaryFieldTransCount,
			IndexMarketDailyTradingSummaryFieldPE,
			IndexMarketDailyTradingSummaryFieldTr,
			IndexMarketDailyTradingSummaryFieldExchange,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "daily_info" {
		t.Fatalf("expected api_name %q, got %v", "daily_info", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,ts_name,com_count,total_share,float_share,total_mv,float_mv,amount,vol,trans_count,pe,tr,exchange" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,ts_name,com_count,total_share,float_share,total_mv,float_mv,amount,vol,trans_count,pe,tr,exchange", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20200320" {
		t.Fatalf("expected trade_date %q, got %v", "20200320", got)
	}

	if got := params["exchange"]; got != "SZ" {
		t.Fatalf("expected exchange %q, got %v", "SZ", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20200320" {
		t.Errorf("expected trade_date %q, got %q", "20200320", first.TradeDate)
	}
	if first.TSCode != "SZ_GME" {
		t.Errorf("expected ts_code %q, got %q", "SZ_GME", first.TSCode)
	}
	if first.TSName != "创业板" {
		t.Errorf("expected ts_name %q, got %q", "创业板", first.TSName)
	}
	if first.ComCount != 802 {
		t.Errorf("expected com_count %v, got %v", 802, first.ComCount)
	}
	if first.TotalShare != 4124.04 {
		t.Errorf("expected total_share %v, got %v", 4124.04, first.TotalShare)
	}
	if first.FloatShare != 3159.24 {
		t.Errorf("expected float_share %v, got %v", 3159.24, first.FloatShare)
	}
	if first.TotalMV != 66494.71 {
		t.Errorf("expected total_mv %v, got %v", 66494.71, first.TotalMV)
	}
	if first.FloatMV != 44955.24 {
		t.Errorf("expected float_mv %v, got %v", 44955.24, first.FloatMV)
	}
	if first.Amount != 1475.76 {
		t.Errorf("expected amount %v, got %v", 1475.76, first.Amount)
	}
	if first.Vol != 99.65 {
		t.Errorf("expected vol %v, got %v", 99.65, first.Vol)
	}
	if first.TransCount != 830 {
		t.Errorf("expected trans_count %v, got %v", 830, first.TransCount)
	}
	if first.PE != 50.37 {
		t.Errorf("expected pe %v, got %v", 50.37, first.PE)
	}
	if first.Tr != 0.0 {
		t.Errorf("expected tr %v, got %v", 0.0, first.Tr)
	}
	if first.Exchange != "SZ" {
		t.Errorf("expected exchange %q, got %q", "SZ", first.Exchange)
	}

	second := items[1]
	if second.TradeDate != "20200320" {
		t.Errorf("expected trade_date %q, got %q", "20200320", second.TradeDate)
	}
	if second.TSCode != "SZ_MARKET" {
		t.Errorf("expected ts_code %q, got %q", "SZ_MARKET", second.TSCode)
	}
	if second.TSName != "深圳市场" {
		t.Errorf("expected ts_name %q, got %q", "深圳市场", second.TSName)
	}
	if second.ComCount != 2220 {
		t.Errorf("expected com_count %v, got %v", 2220, second.ComCount)
	}
	if second.TotalShare != 21657.12 {
		t.Errorf("expected total_share %v, got %v", 21657.12, second.TotalShare)
	}
	if second.FloatShare != 17674.9 {
		t.Errorf("expected float_share %v, got %v", 17674.9, second.FloatShare)
	}
	if second.TotalMV != 236813.99 {
		t.Errorf("expected total_mv %v, got %v", 236813.99, second.TotalMV)
	}
	if second.FloatMV != 184009.16 {
		t.Errorf("expected float_mv %v, got %v", 184009.16, second.FloatMV)
	}
	if second.Amount != 4363.01 {
		t.Errorf("expected amount %v, got %v", 4363.01, second.Amount)
	}
	if second.Vol != 0.0 {
		t.Errorf("expected vol %v, got %v", 0.0, second.Vol)
	}
	if second.TransCount != 0 {
		t.Errorf("expected trans_count %v, got %v", 0, second.TransCount)
	}
	if second.PE != 25.46 {
		t.Errorf("expected pe %v, got %v", 25.46, second.PE)
	}
	if second.Tr != 2.18 {
		t.Errorf("expected tr %v, got %v", 2.18, second.Tr)
	}
	if second.Exchange != "SZ" {
		t.Errorf("expected exchange %q, got %q", "SZ", second.Exchange)
	}
}

func TestIndexMarketDailyTradingSummaryAllFields(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","ts_name","com_count","total_share","float_share","total_mv","float_mv","amount","vol","trans_count","pe","tr","exchange"],"items":[["trade_date","ts_code","ts_name",4,5.5,6.5,7.5,8.5,9.5,10.5,11,12.5,13.5,"exchange"]]}}`))
	})

	items, err := api.MarketDailyTradingSummary(context.Background(), &IndexMarketDailyTradingSummaryParams{
		TradeDate: "20200320",
		Exchange:  "SZ",
		Fields:    IndexMarketDailyTradingSummaryFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,ts_code,ts_name,com_count,total_share,float_share,total_mv,float_mv,amount,vol,trans_count,pe,tr,exchange"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &IndexMarketDailyTradingSummaryItem{
		TradeDate:  "trade_date",
		TSCode:     "ts_code",
		TSName:     "ts_name",
		ComCount:   4,
		TotalShare: 5.5,
		FloatShare: 6.5,
		TotalMV:    7.5,
		FloatMV:    8.5,
		Amount:     9.5,
		Vol:        10.5,
		TransCount: 11,
		PE:         12.5,
		Tr:         13.5,
		Exchange:   "exchange",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestIndexMarketDailyTradingSummaryAPIError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.MarketDailyTradingSummary(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestIndexMarketDailyTradingSummaryWithoutData(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.MarketDailyTradingSummary(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestIndexMarketDailyTradingSummaryAllParams(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.MarketDailyTradingSummary(context.Background(), &IndexMarketDailyTradingSummaryParams{
		TradeDate: "20200320",
		TSCode:    "SZ_MARKET",
		Exchange:  "SZ",
		StartDate: "20200319",
		EndDate:   "20200320",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20200320",
		"ts_code":    "SZ_MARKET",
		"exchange":   "SZ",
		"start_date": "20200319",
		"end_date":   "20200320",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestIndexMarketDailyTradingSummaryInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *IndexMarketDailyTradingSummaryParams
	}{
		{"trade_date with dashes", &IndexMarketDailyTradingSummaryParams{Exchange: "SZ", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &IndexMarketDailyTradingSummaryParams{Exchange: "SZ", TradeDate: "20180532"}},
		{"start_date with dashes", &IndexMarketDailyTradingSummaryParams{TradeDate: "20200320", Exchange: "SZ", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &IndexMarketDailyTradingSummaryParams{TradeDate: "20200320", Exchange: "SZ", StartDate: "20180532"}},
		{"end_date with dashes", &IndexMarketDailyTradingSummaryParams{TradeDate: "20200320", Exchange: "SZ", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &IndexMarketDailyTradingSummaryParams{TradeDate: "20200320", Exchange: "SZ", EndDate: "20180532"}},
		{"unknown field", &IndexMarketDailyTradingSummaryParams{TradeDate: "20200320", Exchange: "SZ", Fields: []string{IndexMarketDailyTradingSummaryFieldTradeDate, "gross_margin"}}},
		{"empty field", &IndexMarketDailyTradingSummaryParams{TradeDate: "20200320", Exchange: "SZ", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.MarketDailyTradingSummary(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexMarketDailyTradingSummaryInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &IndexMarketDailyTradingSummaryParams{
		TradeDate: "20200320",
		Exchange:  "SZ",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.MarketDailyTradingSummary(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexMarketDailyTradingSummaryDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.MarketDailyTradingSummary(context.Background(), &IndexMarketDailyTradingSummaryParams{
		TradeDate: "20200320",
		Exchange:  "SZ",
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

func TestIndexMarketDailyTradingSummaryDecodeError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","com_count"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.MarketDailyTradingSummary(context.Background(), &IndexMarketDailyTradingSummaryParams{
		TradeDate: "20200320",
		Exchange:  "SZ",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestIndexMarketDailyTradingSummaryParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params IndexMarketDailyTradingSummaryParams
		want   string
	}{
		{
			name: "every parameter",
			params: IndexMarketDailyTradingSummaryParams{
				TradeDate: "20200320",
				TSCode:    "SZ_MARKET",
				Exchange:  "SZ",
				StartDate: "20200319",
				EndDate:   "20200320",
			},
			want: `{"trade_date":"20200320","ts_code":"SZ_MARKET","exchange":"SZ","start_date":"20200319","end_date":"20200320"}`,
		},
		{
			name:   "no parameter",
			params: IndexMarketDailyTradingSummaryParams{},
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
