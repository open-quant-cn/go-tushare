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

func TestFundProDailyTechFactors(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","close","pct_change","macd_bfq","rsi_bfq_6"],"items":[["510330.SH","20250618",4.017,0.075,0.0231,55.6],["510330.SH","20250617",4.014,0.349,0.0218,54.2]]}}`))
	})

	items, err := api.ProDailyTechFactors(context.Background(), &FundProDailyTechFactorsParams{
		TSCode: "510330.SH",
		Fields: []string{
			FundProDailyTechFactorsFieldTSCode,
			FundProDailyTechFactorsFieldTradeDate,
			FundProDailyTechFactorsFieldClose,
			FundProDailyTechFactorsFieldPctChange,
			FundProDailyTechFactorsFieldMacdBfq,
			FundProDailyTechFactorsFieldRsiBfq6,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fund_factor_pro" {
		t.Fatalf("expected api_name %q, got %v", "fund_factor_pro", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,close,pct_change,macd_bfq,rsi_bfq_6" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,close,pct_change,macd_bfq,rsi_bfq_6", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "510330.SH" {
		t.Fatalf("expected ts_code %q, got %v", "510330.SH", got)
	}

	if _, ok := params["start_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "510330.SH" {
		t.Errorf("expected ts_code %q, got %q", "510330.SH", first.TSCode)
	}
	if first.TradeDate != "20250618" {
		t.Errorf("expected trade_date %q, got %q", "20250618", first.TradeDate)
	}
	if first.Close != 4.017 {
		t.Errorf("expected close %v, got %v", 4.017, first.Close)
	}
	if first.PctChange != 0.075 {
		t.Errorf("expected pct_change %v, got %v", 0.075, first.PctChange)
	}
	if first.MacdBfq != 0.0231 {
		t.Errorf("expected macd_bfq %v, got %v", 0.0231, first.MacdBfq)
	}
	if first.RsiBfq6 != 55.6 {
		t.Errorf("expected rsi_bfq_6 %v, got %v", 55.6, first.RsiBfq6)
	}

	second := items[1]
	if second.TSCode != "510330.SH" {
		t.Errorf("expected ts_code %q, got %q", "510330.SH", second.TSCode)
	}
	if second.TradeDate != "20250617" {
		t.Errorf("expected trade_date %q, got %q", "20250617", second.TradeDate)
	}
	if second.Close != 4.014 {
		t.Errorf("expected close %v, got %v", 4.014, second.Close)
	}
	if second.PctChange != 0.349 {
		t.Errorf("expected pct_change %v, got %v", 0.349, second.PctChange)
	}
	if second.MacdBfq != 0.0218 {
		t.Errorf("expected macd_bfq %v, got %v", 0.0218, second.MacdBfq)
	}
	if second.RsiBfq6 != 54.2 {
		t.Errorf("expected rsi_bfq_6 %v, got %v", 54.2, second.RsiBfq6)
	}
}

func TestFundProDailyTechFactorsAllFields(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","trade_date_doris","open","high","low","close","pre_close","change","pct_change","vol","amount","asi_bfq","asit_bfq","atr_bfq","bbi_bfq","bias1_bfq","bias2_bfq","bias3_bfq","boll_lower_bfq","boll_mid_bfq","boll_upper_bfq","brar_ar_bfq","brar_br_bfq","cci_bfq","cr_bfq","dfma_dif_bfq","dfma_difma_bfq","dmi_adx_bfq","dmi_adxr_bfq","dmi_mdi_bfq","dmi_pdi_bfq","downdays","updays","dpo_bfq","madpo_bfq","ema_bfq_10","ema_bfq_20","ema_bfq_250","ema_bfq_30","ema_bfq_5","ema_bfq_60","ema_bfq_90","emv_bfq","maemv_bfq","expma_12_bfq","expma_50_bfq","kdj_bfq","kdj_d_bfq","kdj_k_bfq","ktn_down_bfq","ktn_mid_bfq","ktn_upper_bfq","lowdays","topdays","ma_bfq_10","ma_bfq_20","ma_bfq_250","ma_bfq_30","ma_bfq_5","ma_bfq_60","ma_bfq_90","macd_bfq","macd_dea_bfq","macd_dif_bfq","mass_bfq","ma_mass_bfq","mfi_bfq","mtm_bfq","mtmma_bfq","obv_bfq","psy_bfq","psyma_bfq","roc_bfq","maroc_bfq","rsi_bfq_12","rsi_bfq_24","rsi_bfq_6","taq_down_bfq","taq_mid_bfq","taq_up_bfq","trix_bfq","trma_bfq","vr_bfq","wr_bfq","wr1_bfq","xsii_td1_bfq","xsii_td2_bfq","xsii_td3_bfq","xsii_td4_bfq"],"items":[["ts_code","trade_date","trade_date_doris",4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5,14.5,15.5,16.5,17.5,18.5,19.5,20.5,21.5,22.5,23.5,24.5,25.5,26.5,27.5,28.5,29.5,30.5,31.5,32.5,33.5,34.5,35.5,36.5,37.5,38.5,39.5,40.5,41.5,42.5,43.5,44.5,45.5,46.5,47.5,48.5,49.5,50.5,51.5,52.5,53.5,54.5,55.5,56.5,57.5,58.5,59.5,60.5,61.5,62.5,63.5,64.5,65.5,66.5,67.5,68.5,69.5,70.5,71.5,72.5,73.5,74.5,75.5,76.5,77.5,78.5,79.5,80.5,81.5,82.5,83.5,84.5,85.5,86.5,87.5,88.5,89.5,90.5]]}}`))
	})

	items, err := api.ProDailyTechFactors(context.Background(), &FundProDailyTechFactorsParams{
		TSCode: "510330.SH",
		Fields: fundProDailyTechFactorsFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,trade_date_doris,open,high,low,close,pre_close,change,pct_change,vol,amount,asi_bfq,asit_bfq,atr_bfq,bbi_bfq,bias1_bfq,bias2_bfq,bias3_bfq,boll_lower_bfq,boll_mid_bfq,boll_upper_bfq,brar_ar_bfq,brar_br_bfq,cci_bfq,cr_bfq,dfma_dif_bfq,dfma_difma_bfq,dmi_adx_bfq,dmi_adxr_bfq,dmi_mdi_bfq,dmi_pdi_bfq,downdays,updays,dpo_bfq,madpo_bfq,ema_bfq_10,ema_bfq_20,ema_bfq_250,ema_bfq_30,ema_bfq_5,ema_bfq_60,ema_bfq_90,emv_bfq,maemv_bfq,expma_12_bfq,expma_50_bfq,kdj_bfq,kdj_d_bfq,kdj_k_bfq,ktn_down_bfq,ktn_mid_bfq,ktn_upper_bfq,lowdays,topdays,ma_bfq_10,ma_bfq_20,ma_bfq_250,ma_bfq_30,ma_bfq_5,ma_bfq_60,ma_bfq_90,macd_bfq,macd_dea_bfq,macd_dif_bfq,mass_bfq,ma_mass_bfq,mfi_bfq,mtm_bfq,mtmma_bfq,obv_bfq,psy_bfq,psyma_bfq,roc_bfq,maroc_bfq,rsi_bfq_12,rsi_bfq_24,rsi_bfq_6,taq_down_bfq,taq_mid_bfq,taq_up_bfq,trix_bfq,trma_bfq,vr_bfq,wr_bfq,wr1_bfq,xsii_td1_bfq,xsii_td2_bfq,xsii_td3_bfq,xsii_td4_bfq"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FundProDailyTechFactorsItem{
		TSCode:         "ts_code",
		TradeDate:      "trade_date",
		TradeDateDoris: "trade_date_doris",
		Open:           4.5,
		High:           5.5,
		Low:            6.5,
		Close:          7.5,
		PreClose:       8.5,
		Change:         9.5,
		PctChange:      10.5,
		Vol:            11.5,
		Amount:         12.5,
		AsiBfq:         13.5,
		AsitBfq:        14.5,
		AtrBfq:         15.5,
		BbiBfq:         16.5,
		Bias1Bfq:       17.5,
		Bias2Bfq:       18.5,
		Bias3Bfq:       19.5,
		BollLowerBfq:   20.5,
		BollMidBfq:     21.5,
		BollUpperBfq:   22.5,
		BrarArBfq:      23.5,
		BrarBrBfq:      24.5,
		CciBfq:         25.5,
		CrBfq:          26.5,
		DfmaDifBfq:     27.5,
		DfmaDifmaBfq:   28.5,
		DmiAdxBfq:      29.5,
		DmiAdxrBfq:     30.5,
		DmiMdiBfq:      31.5,
		DmiPdiBfq:      32.5,
		Downdays:       33.5,
		Updays:         34.5,
		DpoBfq:         35.5,
		MadpoBfq:       36.5,
		EmaBfq10:       37.5,
		EmaBfq20:       38.5,
		EmaBfq250:      39.5,
		EmaBfq30:       40.5,
		EmaBfq5:        41.5,
		EmaBfq60:       42.5,
		EmaBfq90:       43.5,
		EmvBfq:         44.5,
		MaemvBfq:       45.5,
		Expma12Bfq:     46.5,
		Expma50Bfq:     47.5,
		KdjBfq:         48.5,
		KdjDBfq:        49.5,
		KdjKBfq:        50.5,
		KtnDownBfq:     51.5,
		KtnMidBfq:      52.5,
		KtnUpperBfq:    53.5,
		Lowdays:        54.5,
		Topdays:        55.5,
		MaBfq10:        56.5,
		MaBfq20:        57.5,
		MaBfq250:       58.5,
		MaBfq30:        59.5,
		MaBfq5:         60.5,
		MaBfq60:        61.5,
		MaBfq90:        62.5,
		MacdBfq:        63.5,
		MacdDeaBfq:     64.5,
		MacdDifBfq:     65.5,
		MassBfq:        66.5,
		MaMassBfq:      67.5,
		MfiBfq:         68.5,
		MtmBfq:         69.5,
		MtmmaBfq:       70.5,
		ObvBfq:         71.5,
		PsyBfq:         72.5,
		PsymaBfq:       73.5,
		RocBfq:         74.5,
		MarocBfq:       75.5,
		RsiBfq12:       76.5,
		RsiBfq24:       77.5,
		RsiBfq6:        78.5,
		TaqDownBfq:     79.5,
		TaqMidBfq:      80.5,
		TaqUpBfq:       81.5,
		TrixBfq:        82.5,
		TrmaBfq:        83.5,
		VrBfq:          84.5,
		WrBfq:          85.5,
		Wr1Bfq:         86.5,
		XsiiTd1Bfq:     87.5,
		XsiiTd2Bfq:     88.5,
		XsiiTd3Bfq:     89.5,
		XsiiTd4Bfq:     90.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFundProDailyTechFactorsAPIError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ProDailyTechFactors(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFundProDailyTechFactorsWithoutData(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ProDailyTechFactors(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFundProDailyTechFactorsAllParams(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ProDailyTechFactors(context.Background(), &FundProDailyTechFactorsParams{
		TSCode:    "510330.SH",
		StartDate: "20250101",
		EndDate:   "20250618",
		TradeDate: "20250618",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "510330.SH",
		"start_date": "20250101",
		"end_date":   "20250618",
		"trade_date": "20250618",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestFundProDailyTechFactorsInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FundProDailyTechFactorsParams
	}{
		{"ts_code without suffix", &FundProDailyTechFactorsParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &FundProDailyTechFactorsParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &FundProDailyTechFactorsParams{TSCode: "600000.SH, 600036.SH"}},
		{"start_date with dashes", &FundProDailyTechFactorsParams{TSCode: "510330.SH", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &FundProDailyTechFactorsParams{TSCode: "510330.SH", StartDate: "20180532"}},
		{"end_date with dashes", &FundProDailyTechFactorsParams{TSCode: "510330.SH", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &FundProDailyTechFactorsParams{TSCode: "510330.SH", EndDate: "20180532"}},
		{"trade_date with dashes", &FundProDailyTechFactorsParams{TSCode: "510330.SH", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &FundProDailyTechFactorsParams{TSCode: "510330.SH", TradeDate: "20180532"}},
		{"unknown field", &FundProDailyTechFactorsParams{TSCode: "510330.SH", Fields: []string{FundProDailyTechFactorsFieldTSCode, "gross_margin"}}},
		{"empty field", &FundProDailyTechFactorsParams{TSCode: "510330.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ProDailyTechFactors(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundProDailyTechFactorsInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &FundProDailyTechFactorsParams{
		TSCode: "510330.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ProDailyTechFactors(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundProDailyTechFactorsDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.ProDailyTechFactors(context.Background(), &FundProDailyTechFactorsParams{
		TSCode: "510330.SH",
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

func TestFundProDailyTechFactorsDecodeError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","open"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.ProDailyTechFactors(context.Background(), &FundProDailyTechFactorsParams{
		TSCode: "510330.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFundProDailyTechFactorsParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FundProDailyTechFactorsParams
		want   string
	}{
		{
			name: "every parameter",
			params: FundProDailyTechFactorsParams{
				TSCode:    "510330.SH",
				StartDate: "20250101",
				EndDate:   "20250618",
				TradeDate: "20250618",
			},
			want: `{"ts_code":"510330.SH","start_date":"20250101","end_date":"20250618","trade_date":"20250618"}`,
		},
		{
			name:   "no parameter",
			params: FundProDailyTechFactorsParams{},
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
