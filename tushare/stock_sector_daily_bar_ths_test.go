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

func TestStockSectorDailyBarTHS(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","close","open","high","low","pct_change","vol"],"items":[["865001.TI","20201231",1664.753,1660.706,1671.229,1649.42,0.5646,13224.26],["865001.TI","20201230",1655.407,1644.595,1664.229,1638.11,0.3073,10815.8]]}}`))
	})

	items, err := api.SectorDailyBarTHS(context.Background(), &StockSectorDailyBarTHSParams{
		TradeDate: "20201231",
		Fields: []string{
			StockSectorDailyBarTHSFieldTSCode,
			StockSectorDailyBarTHSFieldTradeDate,
			StockSectorDailyBarTHSFieldClose,
			StockSectorDailyBarTHSFieldOpen,
			StockSectorDailyBarTHSFieldHigh,
			StockSectorDailyBarTHSFieldLow,
			StockSectorDailyBarTHSFieldPctChange,
			StockSectorDailyBarTHSFieldVol,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "ths_daily" {
		t.Fatalf("expected api_name %q, got %v", "ths_daily", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,close,open,high,low,pct_change,vol" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,close,open,high,low,pct_change,vol", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20201231" {
		t.Fatalf("expected trade_date %q, got %v", "20201231", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "865001.TI" {
		t.Errorf("expected ts_code %q, got %q", "865001.TI", first.TSCode)
	}
	if first.TradeDate != "20201231" {
		t.Errorf("expected trade_date %q, got %q", "20201231", first.TradeDate)
	}
	if first.Close != 1664.753 {
		t.Errorf("expected close %v, got %v", 1664.753, first.Close)
	}
	if first.Open != 1660.706 {
		t.Errorf("expected open %v, got %v", 1660.706, first.Open)
	}
	if first.High != 1671.229 {
		t.Errorf("expected high %v, got %v", 1671.229, first.High)
	}
	if first.Low != 1649.42 {
		t.Errorf("expected low %v, got %v", 1649.42, first.Low)
	}
	if first.PctChange != 0.5646 {
		t.Errorf("expected pct_change %v, got %v", 0.5646, first.PctChange)
	}
	if first.Vol != 13224.26 {
		t.Errorf("expected vol %v, got %v", 13224.26, first.Vol)
	}

	second := items[1]
	if second.TSCode != "865001.TI" {
		t.Errorf("expected ts_code %q, got %q", "865001.TI", second.TSCode)
	}
	if second.TradeDate != "20201230" {
		t.Errorf("expected trade_date %q, got %q", "20201230", second.TradeDate)
	}
	if second.Close != 1655.407 {
		t.Errorf("expected close %v, got %v", 1655.407, second.Close)
	}
	if second.Open != 1644.595 {
		t.Errorf("expected open %v, got %v", 1644.595, second.Open)
	}
	if second.High != 1664.229 {
		t.Errorf("expected high %v, got %v", 1664.229, second.High)
	}
	if second.Low != 1638.11 {
		t.Errorf("expected low %v, got %v", 1638.11, second.Low)
	}
	if second.PctChange != 0.3073 {
		t.Errorf("expected pct_change %v, got %v", 0.3073, second.PctChange)
	}
	if second.Vol != 10815.8 {
		t.Errorf("expected vol %v, got %v", 10815.8, second.Vol)
	}
}

func TestStockSectorDailyBarTHSAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","close","open","high","low","pre_close","avg_price","change","pct_change","vol","turnover_rate","total_mv","float_mv"],"items":[["ts_code","trade_date",3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5,14.5]]}}`))
	})

	items, err := api.SectorDailyBarTHS(context.Background(), &StockSectorDailyBarTHSParams{
		TradeDate: "20201231",
		Fields:    stockSectorDailyBarTHSFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,close,open,high,low,pre_close,avg_price,change,pct_change,vol,turnover_rate,total_mv,float_mv"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockSectorDailyBarTHSItem{
		TSCode:       "ts_code",
		TradeDate:    "trade_date",
		Close:        3.5,
		Open:         4.5,
		High:         5.5,
		Low:          6.5,
		PreClose:     7.5,
		AvgPrice:     8.5,
		Change:       9.5,
		PctChange:    10.5,
		Vol:          11.5,
		TurnoverRate: 12.5,
		TotalMV:      13.5,
		FloatMV:      14.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockSectorDailyBarTHSAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.SectorDailyBarTHS(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockSectorDailyBarTHSWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.SectorDailyBarTHS(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockSectorDailyBarTHSAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.SectorDailyBarTHS(context.Background(), &StockSectorDailyBarTHSParams{
		TSCode:    "865001.TI",
		TradeDate: "20201231",
		StartDate: "20201230",
		EndDate:   "20201231",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "865001.TI",
		"trade_date": "20201231",
		"start_date": "20201230",
		"end_date":   "20201231",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockSectorDailyBarTHSInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockSectorDailyBarTHSParams
	}{
		{"trade_date with dashes", &StockSectorDailyBarTHSParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockSectorDailyBarTHSParams{TradeDate: "20180532"}},
		{"start_date with dashes", &StockSectorDailyBarTHSParams{TradeDate: "20201231", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockSectorDailyBarTHSParams{TradeDate: "20201231", StartDate: "20180532"}},
		{"end_date with dashes", &StockSectorDailyBarTHSParams{TradeDate: "20201231", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockSectorDailyBarTHSParams{TradeDate: "20201231", EndDate: "20180532"}},
		{"unknown field", &StockSectorDailyBarTHSParams{TradeDate: "20201231", Fields: []string{StockSectorDailyBarTHSFieldTSCode, "gross_margin"}}},
		{"empty field", &StockSectorDailyBarTHSParams{TradeDate: "20201231", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SectorDailyBarTHS(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSectorDailyBarTHSInvalidRequestOption(t *testing.T) {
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

	params := &StockSectorDailyBarTHSParams{
		TradeDate: "20201231",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SectorDailyBarTHS(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSectorDailyBarTHSDoesNotPaginate(t *testing.T) {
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

	if _, err := api.SectorDailyBarTHS(context.Background(), &StockSectorDailyBarTHSParams{
		TradeDate: "20201231",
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

func TestStockSectorDailyBarTHSDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","close"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.SectorDailyBarTHS(context.Background(), &StockSectorDailyBarTHSParams{
		TradeDate: "20201231",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockSectorDailyBarTHSParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockSectorDailyBarTHSParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockSectorDailyBarTHSParams{
				TSCode:    "865001.TI",
				TradeDate: "20201231",
				StartDate: "20201230",
				EndDate:   "20201231",
			},
			want: `{"ts_code":"865001.TI","trade_date":"20201231","start_date":"20201230","end_date":"20201231"}`,
		},
		{
			name:   "no parameter",
			params: StockSectorDailyBarTHSParams{},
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
