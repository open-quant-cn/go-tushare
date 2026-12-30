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

func TestOptionDailyMemberRanking(t *testing.T) {
	var body map[string]any

	api := newOptionsTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","exchange","stat_dim","opt_code","undl_code","contract_type","indicator_code","rank_no","member_name","indicator_value","change_value"],"items":[["ts_code","trade_date","exchange","stat_dim","opt_code","undl_code","contract_type","indicator_code","rank_no","member_name",1.5,2.5]]}}`))
	})

	items, err := api.OptionDailyMemberRanking(context.Background(), &OptionDailyMemberRankingParams{
		TSCode:    "MO2709.CFX",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
		UndlCode:  "MO",
		Fields: []string{
			OptionDailyMemberRankingFieldTSCode,
			OptionDailyMemberRankingFieldTradeDate,
			OptionDailyMemberRankingFieldExchange,
			OptionDailyMemberRankingFieldStatDim,
			OptionDailyMemberRankingFieldOptCode,
			OptionDailyMemberRankingFieldUndlCode,
			OptionDailyMemberRankingFieldContractType,
			OptionDailyMemberRankingFieldIndicatorCode,
			OptionDailyMemberRankingFieldRankNo,
			OptionDailyMemberRankingFieldMemberName,
			OptionDailyMemberRankingFieldIndicatorValue,
			OptionDailyMemberRankingFieldChangeValue,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "opt_rank_org" {
		t.Fatalf("expected api_name %q, got %v", "opt_rank_org", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,exchange,stat_dim,opt_code,undl_code,contract_type,indicator_code,rank_no,member_name,indicator_value,change_value" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,exchange,stat_dim,opt_code,undl_code,contract_type,indicator_code,rank_no,member_name,indicator_value,change_value", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"ts_code":    "MO2709.CFX",
		"trade_date": "20250102",
		"start_date": "20250101",
		"end_date":   "20250110",
		"undl_code":  "MO",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &OptionDailyMemberRankingItem{
		TSCode:         "ts_code",
		TradeDate:      "trade_date",
		Exchange:       "exchange",
		StatDim:        "stat_dim",
		OptCode:        "opt_code",
		UndlCode:       "undl_code",
		ContractType:   "contract_type",
		IndicatorCode:  "indicator_code",
		RankNo:         "rank_no",
		MemberName:     "member_name",
		IndicatorValue: 1.5,
		ChangeValue:    2.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestOptionDailyMemberRankingParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params OptionDailyMemberRankingParams
		want   string
	}{
		{
			name: "every parameter",
			params: OptionDailyMemberRankingParams{
				TSCode:    "MO2709.CFX",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "20250110",
				UndlCode:  "MO",
			},
			want: `{"ts_code":"MO2709.CFX","trade_date":"20250102","start_date":"20250101","end_date":"20250110","undl_code":"MO"}`,
		},
		{
			name:   "no parameter",
			params: OptionDailyMemberRankingParams{},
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

func TestOptionDailyMemberRankingInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *OptionDailyMemberRankingParams
	}{
		{
			name: "trade_date with dashes",
			params: &OptionDailyMemberRankingParams{
				TSCode:    "MO2709.CFX",
				TradeDate: "2018-05-02",
				StartDate: "20250101",
				EndDate:   "20250110",
				UndlCode:  "MO",
			},
		},
		{
			name: "trade_date out of the calendar",
			params: &OptionDailyMemberRankingParams{
				TSCode:    "MO2709.CFX",
				TradeDate: "20180532",
				StartDate: "20250101",
				EndDate:   "20250110",
				UndlCode:  "MO",
			},
		},
		{
			name: "start_date with dashes",
			params: &OptionDailyMemberRankingParams{
				TSCode:    "MO2709.CFX",
				TradeDate: "20250102",
				StartDate: "2018-05-02",
				EndDate:   "20250110",
				UndlCode:  "MO",
			},
		},
		{
			name: "start_date out of the calendar",
			params: &OptionDailyMemberRankingParams{
				TSCode:    "MO2709.CFX",
				TradeDate: "20250102",
				StartDate: "20180532",
				EndDate:   "20250110",
				UndlCode:  "MO",
			},
		},
		{
			name: "end_date with dashes",
			params: &OptionDailyMemberRankingParams{
				TSCode:    "MO2709.CFX",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "2018-05-02",
				UndlCode:  "MO",
			},
		},
		{
			name: "end_date out of the calendar",
			params: &OptionDailyMemberRankingParams{
				TSCode:    "MO2709.CFX",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "20180532",
				UndlCode:  "MO",
			},
		},
		{
			name: "unknown field",
			params: &OptionDailyMemberRankingParams{
				TSCode:    "MO2709.CFX",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "20250110",
				UndlCode:  "MO",
				Fields: []string{
					OptionDailyMemberRankingFieldTSCode,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &OptionDailyMemberRankingParams{
				TSCode:    "MO2709.CFX",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "20250110",
				UndlCode:  "MO",
				Fields:    []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.OptionDailyMemberRanking(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestOptionDailyMemberRankingAPIError(t *testing.T) {
	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.OptionDailyMemberRanking(context.Background(), &OptionDailyMemberRankingParams{
		TSCode:    "MO2709.CFX",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
		UndlCode:  "MO",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestOptionDailyMemberRankingWithoutData(t *testing.T) {
	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.OptionDailyMemberRanking(context.Background(), &OptionDailyMemberRankingParams{
		TSCode:    "MO2709.CFX",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
		UndlCode:  "MO",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestOptionDailyMemberRankingDecodeError(t *testing.T) {
	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","exchange","stat_dim","opt_code","undl_code","contract_type","indicator_code","rank_no","member_name","indicator_value","change_value"],"items":[["ts_code","trade_date","exchange","stat_dim","opt_code","undl_code","contract_type","indicator_code","rank_no","member_name","0.5",2.5]]}}`))
	})

	items, err := api.OptionDailyMemberRanking(context.Background(), &OptionDailyMemberRankingParams{
		TSCode:    "MO2709.CFX",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
		UndlCode:  "MO",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestOptionDailyMemberRankingDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newOptionsTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.OptionDailyMemberRanking(context.Background(), &OptionDailyMemberRankingParams{
		TSCode:    "MO2709.CFX",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
		UndlCode:  "MO",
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

func TestOptionDailyMemberRankingInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &OptionDailyMemberRankingParams{
		TSCode:    "MO2709.CFX",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
		UndlCode:  "MO",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.OptionDailyMemberRanking(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestOptionDailyMemberRankingNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.OptionDailyMemberRanking(context.Background(), nil)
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
