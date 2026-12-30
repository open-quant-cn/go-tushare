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

func TestFuturesDailyWarehouseReceipt(t *testing.T) {
	var body map[string]any

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","symbol","fut_name","warehouse","wh_id","pre_vol","vol","vol_chg","area","year","grade","brand","place","pd","is_ct","unit","exchange","fore_vol"],"items":[["trade_date","symbol","fut_name","warehouse","wh_id",1,2,3,"area","year","grade","brand","place",4,"is_ct","unit","exchange","fore_vol"]]}}`))
	})

	items, err := api.FuturesDailyWarehouseReceipt(context.Background(), &FuturesDailyWarehouseReceiptParams{
		TradeDate: "20250102",
		Symbol:    "ZN",
		StartDate: "20250101",
		EndDate:   "20250110",
		Exchange:  ExchangeCFFEX,
		Fields: []string{
			FuturesDailyWarehouseReceiptFieldTradeDate,
			FuturesDailyWarehouseReceiptFieldSymbol,
			FuturesDailyWarehouseReceiptFieldFutName,
			FuturesDailyWarehouseReceiptFieldWarehouse,
			FuturesDailyWarehouseReceiptFieldWhID,
			FuturesDailyWarehouseReceiptFieldPreVol,
			FuturesDailyWarehouseReceiptFieldVol,
			FuturesDailyWarehouseReceiptFieldVolChg,
			FuturesDailyWarehouseReceiptFieldArea,
			FuturesDailyWarehouseReceiptFieldYear,
			FuturesDailyWarehouseReceiptFieldGrade,
			FuturesDailyWarehouseReceiptFieldBrand,
			FuturesDailyWarehouseReceiptFieldPlace,
			FuturesDailyWarehouseReceiptFieldPd,
			FuturesDailyWarehouseReceiptFieldIsCT,
			FuturesDailyWarehouseReceiptFieldUnit,
			FuturesDailyWarehouseReceiptFieldExchange,
			FuturesDailyWarehouseReceiptFieldForeVol,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fut_wsr" {
		t.Fatalf("expected api_name %q, got %v", "fut_wsr", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,symbol,fut_name,warehouse,wh_id,pre_vol,vol,vol_chg,area,year,grade,brand,place,pd,is_ct,unit,exchange,fore_vol" {
		t.Fatalf("expected fields %q, got %v", "trade_date,symbol,fut_name,warehouse,wh_id,pre_vol,vol,vol_chg,area,year,grade,brand,place,pd,is_ct,unit,exchange,fore_vol", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"trade_date": "20250102",
		"symbol":     "ZN",
		"start_date": "20250101",
		"end_date":   "20250110",
		"exchange":   "CFFEX",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FuturesDailyWarehouseReceiptItem{
		TradeDate: "trade_date",
		Symbol:    "symbol",
		FutName:   "fut_name",
		Warehouse: "warehouse",
		WhID:      "wh_id",
		PreVol:    1,
		Vol:       2,
		VolChg:    3,
		Area:      "area",
		Year:      "year",
		Grade:     "grade",
		Brand:     "brand",
		Place:     "place",
		Pd:        4,
		IsCT:      "is_ct",
		Unit:      "unit",
		Exchange:  "exchange",
		ForeVol:   "fore_vol",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFuturesDailyWarehouseReceiptParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FuturesDailyWarehouseReceiptParams
		want   string
	}{
		{
			name: "every parameter",
			params: FuturesDailyWarehouseReceiptParams{
				TradeDate: "20250102",
				Symbol:    "ZN",
				StartDate: "20250101",
				EndDate:   "20250110",
				Exchange:  ExchangeCFFEX,
			},
			want: `{"trade_date":"20250102","symbol":"ZN","start_date":"20250101","end_date":"20250110","exchange":"CFFEX"}`,
		},
		{
			name:   "no parameter",
			params: FuturesDailyWarehouseReceiptParams{},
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

func TestFuturesDailyWarehouseReceiptInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FuturesDailyWarehouseReceiptParams
	}{
		{
			name: "trade_date with dashes",
			params: &FuturesDailyWarehouseReceiptParams{
				TradeDate: "2018-05-02",
				Symbol:    "ZN",
				StartDate: "20250101",
				EndDate:   "20250110",
				Exchange:  ExchangeCFFEX,
			},
		},
		{
			name: "trade_date out of the calendar",
			params: &FuturesDailyWarehouseReceiptParams{
				TradeDate: "20180532",
				Symbol:    "ZN",
				StartDate: "20250101",
				EndDate:   "20250110",
				Exchange:  ExchangeCFFEX,
			},
		},
		{
			name: "start_date with dashes",
			params: &FuturesDailyWarehouseReceiptParams{
				TradeDate: "20250102",
				Symbol:    "ZN",
				StartDate: "2018-05-02",
				EndDate:   "20250110",
				Exchange:  ExchangeCFFEX,
			},
		},
		{
			name: "start_date out of the calendar",
			params: &FuturesDailyWarehouseReceiptParams{
				TradeDate: "20250102",
				Symbol:    "ZN",
				StartDate: "20180532",
				EndDate:   "20250110",
				Exchange:  ExchangeCFFEX,
			},
		},
		{
			name: "end_date with dashes",
			params: &FuturesDailyWarehouseReceiptParams{
				TradeDate: "20250102",
				Symbol:    "ZN",
				StartDate: "20250101",
				EndDate:   "2018-05-02",
				Exchange:  ExchangeCFFEX,
			},
		},
		{
			name: "end_date out of the calendar",
			params: &FuturesDailyWarehouseReceiptParams{
				TradeDate: "20250102",
				Symbol:    "ZN",
				StartDate: "20250101",
				EndDate:   "20180532",
				Exchange:  ExchangeCFFEX,
			},
		},
		{
			name: "unknown exchange",
			params: &FuturesDailyWarehouseReceiptParams{
				TradeDate: "20250102",
				Symbol:    "ZN",
				StartDate: "20250101",
				EndDate:   "20250110",
				Exchange:  "XXXX",
			},
		},
		{
			name: "unknown field",
			params: &FuturesDailyWarehouseReceiptParams{
				TradeDate: "20250102",
				Symbol:    "ZN",
				StartDate: "20250101",
				EndDate:   "20250110",
				Exchange:  ExchangeCFFEX,
				Fields: []string{
					FuturesDailyWarehouseReceiptFieldTradeDate,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &FuturesDailyWarehouseReceiptParams{
				TradeDate: "20250102",
				Symbol:    "ZN",
				StartDate: "20250101",
				EndDate:   "20250110",
				Exchange:  ExchangeCFFEX,
				Fields:    []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FuturesDailyWarehouseReceipt(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFuturesDailyWarehouseReceiptAPIError(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.FuturesDailyWarehouseReceipt(context.Background(), &FuturesDailyWarehouseReceiptParams{
		TradeDate: "20250102",
		Symbol:    "ZN",
		StartDate: "20250101",
		EndDate:   "20250110",
		Exchange:  ExchangeCFFEX,
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFuturesDailyWarehouseReceiptWithoutData(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FuturesDailyWarehouseReceipt(context.Background(), &FuturesDailyWarehouseReceiptParams{
		TradeDate: "20250102",
		Symbol:    "ZN",
		StartDate: "20250101",
		EndDate:   "20250110",
		Exchange:  ExchangeCFFEX,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFuturesDailyWarehouseReceiptDecodeError(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","symbol","fut_name","warehouse","wh_id","pre_vol","vol","vol_chg","area","year","grade","brand","place","pd","is_ct","unit","exchange","fore_vol"],"items":[["trade_date","symbol","fut_name","warehouse","wh_id","0.5",2,3,"area","year","grade","brand","place",4,"is_ct","unit","exchange","fore_vol"]]}}`))
	})

	items, err := api.FuturesDailyWarehouseReceipt(context.Background(), &FuturesDailyWarehouseReceiptParams{
		TradeDate: "20250102",
		Symbol:    "ZN",
		StartDate: "20250101",
		EndDate:   "20250110",
		Exchange:  ExchangeCFFEX,
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFuturesDailyWarehouseReceiptDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)

		var body struct {
			Params map[string]any `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		params = body.Params

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date"],"items":[["trade_date"]],"has_more":true}}`))
	})

	if _, err := api.FuturesDailyWarehouseReceipt(context.Background(), &FuturesDailyWarehouseReceiptParams{
		TradeDate: "20250102",
		Symbol:    "ZN",
		StartDate: "20250101",
		EndDate:   "20250110",
		Exchange:  ExchangeCFFEX,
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

func TestFuturesDailyWarehouseReceiptInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &FuturesDailyWarehouseReceiptParams{
		TradeDate: "20250102",
		Symbol:    "ZN",
		StartDate: "20250101",
		EndDate:   "20250110",
		Exchange:  ExchangeCFFEX,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FuturesDailyWarehouseReceipt(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFuturesDailyWarehouseReceiptNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FuturesDailyWarehouseReceipt(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}
}
