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

func TestIndexDailyFundamentals(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","turnover_rate","pe"],"items":[["000001.SH","20181018",0.38,11.92],["000905.SH","20181018",0.82,18.03]]}}`))
	})

	items, err := api.DailyFundamentals(context.Background(), &IndexDailyFundamentalsParams{
		TradeDate: "20181018",
		Fields: []string{
			IndexDailyFundamentalsFieldTSCode,
			IndexDailyFundamentalsFieldTradeDate,
			IndexDailyFundamentalsFieldTurnoverRate,
			IndexDailyFundamentalsFieldPE,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "index_dailybasic" {
		t.Fatalf("expected api_name %q, got %v", "index_dailybasic", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,turnover_rate,pe" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,turnover_rate,pe", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20181018" {
		t.Fatalf("expected trade_date %q, got %v", "20181018", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "000001.SH" {
		t.Errorf("expected ts_code %q, got %q", "000001.SH", first.TSCode)
	}
	if first.TradeDate != "20181018" {
		t.Errorf("expected trade_date %q, got %q", "20181018", first.TradeDate)
	}
	if first.TurnoverRate != 0.38 {
		t.Errorf("expected turnover_rate %v, got %v", 0.38, first.TurnoverRate)
	}
	if first.PE != 11.92 {
		t.Errorf("expected pe %v, got %v", 11.92, first.PE)
	}

	second := items[1]
	if second.TSCode != "000905.SH" {
		t.Errorf("expected ts_code %q, got %q", "000905.SH", second.TSCode)
	}
	if second.TradeDate != "20181018" {
		t.Errorf("expected trade_date %q, got %q", "20181018", second.TradeDate)
	}
	if second.TurnoverRate != 0.82 {
		t.Errorf("expected turnover_rate %v, got %v", 0.82, second.TurnoverRate)
	}
	if second.PE != 18.03 {
		t.Errorf("expected pe %v, got %v", 18.03, second.PE)
	}
}

func TestIndexDailyFundamentalsAllFields(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","total_mv","float_mv","total_share","float_share","free_share","turnover_rate","turnover_rate_f","pe","pe_ttm","pb"],"items":[["ts_code","trade_date",3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5]]}}`))
	})

	items, err := api.DailyFundamentals(context.Background(), &IndexDailyFundamentalsParams{
		TradeDate: "20181018",
		Fields:    IndexDailyFundamentalsFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,total_mv,float_mv,total_share,float_share,free_share,turnover_rate,turnover_rate_f,pe,pe_ttm,pb"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &IndexDailyFundamentalsItem{
		TSCode:        "ts_code",
		TradeDate:     "trade_date",
		TotalMV:       3.5,
		FloatMV:       4.5,
		TotalShare:    5.5,
		FloatShare:    6.5,
		FreeShare:     7.5,
		TurnoverRate:  8.5,
		TurnoverRateF: 9.5,
		PE:            10.5,
		PETtm:         11.5,
		PB:            12.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestIndexDailyFundamentalsAPIError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyFundamentals(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestIndexDailyFundamentalsWithoutData(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyFundamentals(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestIndexDailyFundamentalsAllParams(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyFundamentals(context.Background(), &IndexDailyFundamentalsParams{
		TradeDate: "20181018",
		TSCode:    "000001.SH",
		StartDate: "20181001",
		EndDate:   "20181018",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20181018",
		"ts_code":    "000001.SH",
		"start_date": "20181001",
		"end_date":   "20181018",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestIndexDailyFundamentalsInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *IndexDailyFundamentalsParams
	}{
		{"trade_date with dashes", &IndexDailyFundamentalsParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &IndexDailyFundamentalsParams{TradeDate: "20180532"}},
		{"ts_code without suffix", &IndexDailyFundamentalsParams{TradeDate: "20181018", TSCode: "600000"}},
		{"ts_code with an unknown suffix", &IndexDailyFundamentalsParams{TradeDate: "20181018", TSCode: "600000.HK"}},
		{"ts_code with a space", &IndexDailyFundamentalsParams{TradeDate: "20181018", TSCode: "600000.SH, 600036.SH"}},
		{"start_date with dashes", &IndexDailyFundamentalsParams{TradeDate: "20181018", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &IndexDailyFundamentalsParams{TradeDate: "20181018", StartDate: "20180532"}},
		{"end_date with dashes", &IndexDailyFundamentalsParams{TradeDate: "20181018", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &IndexDailyFundamentalsParams{TradeDate: "20181018", EndDate: "20180532"}},
		{"unknown field", &IndexDailyFundamentalsParams{TradeDate: "20181018", Fields: []string{IndexDailyFundamentalsFieldTSCode, "gross_margin"}}},
		{"empty field", &IndexDailyFundamentalsParams{TradeDate: "20181018", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyFundamentals(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexDailyFundamentalsInvalidRequestOption(t *testing.T) {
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

	params := &IndexDailyFundamentalsParams{
		TradeDate: "20181018",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyFundamentals(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexDailyFundamentalsDoesNotPaginate(t *testing.T) {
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

	if _, err := api.DailyFundamentals(context.Background(), &IndexDailyFundamentalsParams{
		TradeDate: "20181018",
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

func TestIndexDailyFundamentalsDecodeError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","total_mv"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.DailyFundamentals(context.Background(), &IndexDailyFundamentalsParams{
		TradeDate: "20181018",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestIndexDailyFundamentalsParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params IndexDailyFundamentalsParams
		want   string
	}{
		{
			name: "every parameter",
			params: IndexDailyFundamentalsParams{
				TradeDate: "20181018",
				TSCode:    "000001.SH",
				StartDate: "20181001",
				EndDate:   "20181018",
			},
			want: `{"trade_date":"20181018","ts_code":"000001.SH","start_date":"20181001","end_date":"20181018"}`,
		},
		{
			name:   "no parameter",
			params: IndexDailyFundamentalsParams{},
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
