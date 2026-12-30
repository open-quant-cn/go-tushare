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

func TestUSFuturesOptionsPositionDetail(t *testing.T) {
	var body map[string]any

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","report_date","report_type","trader_type","pub_date","market_name","exchange","product","asset_class","long_pos","short_pos","spread_pos","long_chg","short_chg","spread_chg","long_ratio","short_ratio","spread_ratio","long_traders","short_traders","spread_traders","open_interest","oi_chg"],"items":[["ts_code","report_date","report_type","trader_type","pub_date","market_name","exchange","product","asset_class",1.5,2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,1,2,3,10.5,11.5]]}}`))
	})

	items, err := api.USFuturesOptionsPositionDetail(context.Background(), &USFuturesOptionsPositionDetailParams{
		TSCode:    "43874Q",
		PubDate:   "20250102",
		StartDate: "20250102",
		EndDate:   "20250131",
		Exchange:  "CME",
		Fields: []string{
			USFuturesOptionsPositionDetailFieldTSCode,
			USFuturesOptionsPositionDetailFieldReportDate,
			USFuturesOptionsPositionDetailFieldReportType,
			USFuturesOptionsPositionDetailFieldTraderType,
			USFuturesOptionsPositionDetailFieldPubDate,
			USFuturesOptionsPositionDetailFieldMarketName,
			USFuturesOptionsPositionDetailFieldExchange,
			USFuturesOptionsPositionDetailFieldProduct,
			USFuturesOptionsPositionDetailFieldAssetClass,
			USFuturesOptionsPositionDetailFieldLongPos,
			USFuturesOptionsPositionDetailFieldShortPos,
			USFuturesOptionsPositionDetailFieldSpreadPos,
			USFuturesOptionsPositionDetailFieldLongChg,
			USFuturesOptionsPositionDetailFieldShortChg,
			USFuturesOptionsPositionDetailFieldSpreadChg,
			USFuturesOptionsPositionDetailFieldLongRatio,
			USFuturesOptionsPositionDetailFieldShortRatio,
			USFuturesOptionsPositionDetailFieldSpreadRatio,
			USFuturesOptionsPositionDetailFieldLongTraders,
			USFuturesOptionsPositionDetailFieldShortTraders,
			USFuturesOptionsPositionDetailFieldSpreadTraders,
			USFuturesOptionsPositionDetailFieldOpenInterest,
			USFuturesOptionsPositionDetailFieldOIChg,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "us_fut_cot_tff" {
		t.Fatalf("expected api_name %q, got %v", "us_fut_cot_tff", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,report_date,report_type,trader_type,pub_date,market_name,exchange,product,asset_class,long_pos,short_pos,spread_pos,long_chg,short_chg,spread_chg,long_ratio,short_ratio,spread_ratio,long_traders,short_traders,spread_traders,open_interest,oi_chg" {
		t.Fatalf("expected fields %q, got %v", "ts_code,report_date,report_type,trader_type,pub_date,market_name,exchange,product,asset_class,long_pos,short_pos,spread_pos,long_chg,short_chg,spread_chg,long_ratio,short_ratio,spread_ratio,long_traders,short_traders,spread_traders,open_interest,oi_chg", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"ts_code":    "43874Q",
		"pub_date":   "20250102",
		"start_date": "20250102",
		"end_date":   "20250131",
		"exchange":   "CME",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &USFuturesOptionsPositionDetailItem{
		TSCode:        "ts_code",
		ReportDate:    "report_date",
		ReportType:    "report_type",
		TraderType:    "trader_type",
		PubDate:       "pub_date",
		MarketName:    "market_name",
		Exchange:      "exchange",
		Product:       "product",
		AssetClass:    "asset_class",
		LongPos:       1.5,
		ShortPos:      2.5,
		SpreadPos:     3.5,
		LongChg:       4.5,
		ShortChg:      5.5,
		SpreadChg:     6.5,
		LongRatio:     7.5,
		ShortRatio:    8.5,
		SpreadRatio:   9.5,
		LongTraders:   1,
		ShortTraders:  2,
		SpreadTraders: 3,
		OpenInterest:  10.5,
		OIChg:         11.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestUSFuturesOptionsPositionDetailParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params USFuturesOptionsPositionDetailParams
		want   string
	}{
		{
			name: "every parameter",
			params: USFuturesOptionsPositionDetailParams{
				TSCode:    "43874Q",
				PubDate:   "20250102",
				StartDate: "20250102",
				EndDate:   "20250131",
				Exchange:  "CME",
			},
			want: `{"ts_code":"43874Q","pub_date":"20250102","start_date":"20250102","end_date":"20250131","exchange":"CME"}`,
		},
		{
			name:   "no parameter",
			params: USFuturesOptionsPositionDetailParams{},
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

func TestUSFuturesOptionsPositionDetailInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *USFuturesOptionsPositionDetailParams
	}{
		{
			name: "pub_date with dashes",
			params: &USFuturesOptionsPositionDetailParams{
				TSCode:    "43874Q",
				PubDate:   "2018-05-02",
				StartDate: "20250102",
				EndDate:   "20250131",
				Exchange:  "CME",
			},
		},
		{
			name: "pub_date out of the calendar",
			params: &USFuturesOptionsPositionDetailParams{
				TSCode:    "43874Q",
				PubDate:   "20180532",
				StartDate: "20250102",
				EndDate:   "20250131",
				Exchange:  "CME",
			},
		},
		{
			name: "start_date with dashes",
			params: &USFuturesOptionsPositionDetailParams{
				TSCode:    "43874Q",
				PubDate:   "20250102",
				StartDate: "2018-05-02",
				EndDate:   "20250131",
				Exchange:  "CME",
			},
		},
		{
			name: "start_date out of the calendar",
			params: &USFuturesOptionsPositionDetailParams{
				TSCode:    "43874Q",
				PubDate:   "20250102",
				StartDate: "20180532",
				EndDate:   "20250131",
				Exchange:  "CME",
			},
		},
		{
			name: "end_date with dashes",
			params: &USFuturesOptionsPositionDetailParams{
				TSCode:    "43874Q",
				PubDate:   "20250102",
				StartDate: "20250102",
				EndDate:   "2018-05-02",
				Exchange:  "CME",
			},
		},
		{
			name: "end_date out of the calendar",
			params: &USFuturesOptionsPositionDetailParams{
				TSCode:    "43874Q",
				PubDate:   "20250102",
				StartDate: "20250102",
				EndDate:   "20180532",
				Exchange:  "CME",
			},
		},
		{
			name: "unknown field",
			params: &USFuturesOptionsPositionDetailParams{
				TSCode:    "43874Q",
				PubDate:   "20250102",
				StartDate: "20250102",
				EndDate:   "20250131",
				Exchange:  "CME",
				Fields: []string{
					USFuturesOptionsPositionDetailFieldTSCode,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &USFuturesOptionsPositionDetailParams{
				TSCode:    "43874Q",
				PubDate:   "20250102",
				StartDate: "20250102",
				EndDate:   "20250131",
				Exchange:  "CME",
				Fields:    []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.USFuturesOptionsPositionDetail(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestUSFuturesOptionsPositionDetailAPIError(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.USFuturesOptionsPositionDetail(context.Background(), &USFuturesOptionsPositionDetailParams{
		TSCode:    "43874Q",
		PubDate:   "20250102",
		StartDate: "20250102",
		EndDate:   "20250131",
		Exchange:  "CME",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestUSFuturesOptionsPositionDetailWithoutData(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.USFuturesOptionsPositionDetail(context.Background(), &USFuturesOptionsPositionDetailParams{
		TSCode:    "43874Q",
		PubDate:   "20250102",
		StartDate: "20250102",
		EndDate:   "20250131",
		Exchange:  "CME",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestUSFuturesOptionsPositionDetailDecodeError(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","report_date","report_type","trader_type","pub_date","market_name","exchange","product","asset_class","long_pos","short_pos","spread_pos","long_chg","short_chg","spread_chg","long_ratio","short_ratio","spread_ratio","long_traders","short_traders","spread_traders","open_interest","oi_chg"],"items":[["ts_code","report_date","report_type","trader_type","pub_date","market_name","exchange","product","asset_class","0.5",2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,1,2,3,10.5,11.5]]}}`))
	})

	items, err := api.USFuturesOptionsPositionDetail(context.Background(), &USFuturesOptionsPositionDetailParams{
		TSCode:    "43874Q",
		PubDate:   "20250102",
		StartDate: "20250102",
		EndDate:   "20250131",
		Exchange:  "CME",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestUSFuturesOptionsPositionDetailDoesNotPaginate(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["ts_code"]],"has_more":true}}`))
	})

	if _, err := api.USFuturesOptionsPositionDetail(context.Background(), &USFuturesOptionsPositionDetailParams{
		TSCode:    "43874Q",
		PubDate:   "20250102",
		StartDate: "20250102",
		EndDate:   "20250131",
		Exchange:  "CME",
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

func TestUSFuturesOptionsPositionDetailInvalidRequestOption(t *testing.T) {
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

	params := &USFuturesOptionsPositionDetailParams{
		TSCode:    "43874Q",
		PubDate:   "20250102",
		StartDate: "20250102",
		EndDate:   "20250131",
		Exchange:  "CME",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.USFuturesOptionsPositionDetail(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestUSFuturesOptionsPositionDetailNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.USFuturesOptionsPositionDetail(context.Background(), nil)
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
