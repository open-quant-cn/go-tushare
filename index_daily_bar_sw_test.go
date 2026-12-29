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

func TestIndexDailyBarSW(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","name","open","close","vol","pe","pb"],"items":[["801001.SI","20230705","申万50",2972.86,2946.53,275984.0,13.99,1.91],["801002.SI","20230705","申万中小",6963.37,6896.69,1540720.0,21.19,2.47]]}}`))
	})

	items, err := api.DailyBarSW(context.Background(), &IndexDailyBarSWParams{
		TradeDate: "20230705",
		Fields: []string{
			IndexDailyBarSWFieldTSCode,
			IndexDailyBarSWFieldTradeDate,
			IndexDailyBarSWFieldName,
			IndexDailyBarSWFieldOpen,
			IndexDailyBarSWFieldClose,
			IndexDailyBarSWFieldVol,
			IndexDailyBarSWFieldPE,
			IndexDailyBarSWFieldPB,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "sw_daily" {
		t.Fatalf("expected api_name %q, got %v", "sw_daily", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,name,open,close,vol,pe,pb" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,name,open,close,vol,pe,pb", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20230705" {
		t.Fatalf("expected trade_date %q, got %v", "20230705", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "801001.SI" {
		t.Errorf("expected ts_code %q, got %q", "801001.SI", first.TSCode)
	}
	if first.TradeDate != "20230705" {
		t.Errorf("expected trade_date %q, got %q", "20230705", first.TradeDate)
	}
	if first.Name != "申万50" {
		t.Errorf("expected name %q, got %q", "申万50", first.Name)
	}
	if first.Open != 2972.86 {
		t.Errorf("expected open %v, got %v", 2972.86, first.Open)
	}
	if first.Close != 2946.53 {
		t.Errorf("expected close %v, got %v", 2946.53, first.Close)
	}
	if first.Vol != 275984.0 {
		t.Errorf("expected vol %v, got %v", 275984.0, first.Vol)
	}
	if first.PE != 13.99 {
		t.Errorf("expected pe %v, got %v", 13.99, first.PE)
	}
	if first.PB != 1.91 {
		t.Errorf("expected pb %v, got %v", 1.91, first.PB)
	}

	second := items[1]
	if second.TSCode != "801002.SI" {
		t.Errorf("expected ts_code %q, got %q", "801002.SI", second.TSCode)
	}
	if second.TradeDate != "20230705" {
		t.Errorf("expected trade_date %q, got %q", "20230705", second.TradeDate)
	}
	if second.Name != "申万中小" {
		t.Errorf("expected name %q, got %q", "申万中小", second.Name)
	}
	if second.Open != 6963.37 {
		t.Errorf("expected open %v, got %v", 6963.37, second.Open)
	}
	if second.Close != 6896.69 {
		t.Errorf("expected close %v, got %v", 6896.69, second.Close)
	}
	if second.Vol != 1540720.0 {
		t.Errorf("expected vol %v, got %v", 1540720.0, second.Vol)
	}
	if second.PE != 21.19 {
		t.Errorf("expected pe %v, got %v", 21.19, second.PE)
	}
	if second.PB != 2.47 {
		t.Errorf("expected pb %v, got %v", 2.47, second.PB)
	}
}

func TestIndexDailyBarSWAllFields(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","name","open","low","high","close","change","pct_change","vol","amount","pe","pb","float_mv","total_mv"],"items":[["ts_code","trade_date","name",4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5,14.5,15.5]]}}`))
	})

	items, err := api.DailyBarSW(context.Background(), &IndexDailyBarSWParams{
		TradeDate: "20230705",
		Fields:    indexDailyBarSWFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,name,open,low,high,close,change,pct_change,vol,amount,pe,pb,float_mv,total_mv"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &IndexDailyBarSWItem{
		TSCode:    "ts_code",
		TradeDate: "trade_date",
		Name:      "name",
		Open:      4.5,
		Low:       5.5,
		High:      6.5,
		Close:     7.5,
		Change:    8.5,
		PctChange: 9.5,
		Vol:       10.5,
		Amount:    11.5,
		PE:        12.5,
		PB:        13.5,
		FloatMV:   14.5,
		TotalMV:   15.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestIndexDailyBarSWAPIError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyBarSW(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestIndexDailyBarSWWithoutData(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyBarSW(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestIndexDailyBarSWAllParams(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyBarSW(context.Background(), &IndexDailyBarSWParams{
		TSCode:    "801001.SI",
		TradeDate: "20230705",
		StartDate: "20230701",
		EndDate:   "20230705",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "801001.SI",
		"trade_date": "20230705",
		"start_date": "20230701",
		"end_date":   "20230705",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestIndexDailyBarSWInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *IndexDailyBarSWParams
	}{
		{"trade_date with dashes", &IndexDailyBarSWParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &IndexDailyBarSWParams{TradeDate: "20180532"}},
		{"start_date with dashes", &IndexDailyBarSWParams{TradeDate: "20230705", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &IndexDailyBarSWParams{TradeDate: "20230705", StartDate: "20180532"}},
		{"end_date with dashes", &IndexDailyBarSWParams{TradeDate: "20230705", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &IndexDailyBarSWParams{TradeDate: "20230705", EndDate: "20180532"}},
		{"unknown field", &IndexDailyBarSWParams{TradeDate: "20230705", Fields: []string{IndexDailyBarSWFieldTSCode, "gross_margin"}}},
		{"empty field", &IndexDailyBarSWParams{TradeDate: "20230705", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyBarSW(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexDailyBarSWInvalidRequestOption(t *testing.T) {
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

	params := &IndexDailyBarSWParams{
		TradeDate: "20230705",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyBarSW(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexDailyBarSWDoesNotPaginate(t *testing.T) {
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

	if _, err := api.DailyBarSW(context.Background(), &IndexDailyBarSWParams{
		TradeDate: "20230705",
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

func TestIndexDailyBarSWDecodeError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","open"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.DailyBarSW(context.Background(), &IndexDailyBarSWParams{
		TradeDate: "20230705",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestIndexDailyBarSWParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params IndexDailyBarSWParams
		want   string
	}{
		{
			name: "every parameter",
			params: IndexDailyBarSWParams{
				TSCode:    "801001.SI",
				TradeDate: "20230705",
				StartDate: "20230701",
				EndDate:   "20230705",
			},
			want: `{"ts_code":"801001.SI","trade_date":"20230705","start_date":"20230701","end_date":"20230705"}`,
		},
		{
			name:   "no parameter",
			params: IndexDailyBarSWParams{},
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
