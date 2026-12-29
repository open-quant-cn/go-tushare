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

func TestStockIncomeStatement(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","end_date","total_revenue","n_income_attr_p"],"items":[["600000.SH","20180502","20180331",1218.75,65.86],["600000.SH","20180830","20180630",1234.56,70.12]]}}`))
	})

	items, err := api.IncomeStatement(context.Background(), &StockIncomeStatementParams{
		TSCode: "600000.SH",
		Fields: []string{
			StockIncomeStatementFieldTSCode,
			StockIncomeStatementFieldAnnDate,
			StockIncomeStatementFieldEndDate,
			StockIncomeStatementFieldTotalRevenue,
			StockIncomeStatementFieldNIncomeAttrP,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "income" {
		t.Fatalf("expected api_name %q, got %v", "income", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,ann_date,end_date,total_revenue,n_income_attr_p" {
		t.Fatalf("expected fields %q, got %v", "ts_code,ann_date,end_date,total_revenue,n_income_attr_p", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "600000.SH" {
		t.Fatalf("expected ts_code %q, got %v", "600000.SH", got)
	}

	if _, ok := params["ann_date"]; ok {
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
	if first.EndDate != "20180331" {
		t.Errorf("expected end_date %q, got %q", "20180331", first.EndDate)
	}
	if first.TotalRevenue != 1218.75 {
		t.Errorf("expected total_revenue %v, got %v", 1218.75, first.TotalRevenue)
	}
	if first.NIncomeAttrP != 65.86 {
		t.Errorf("expected n_income_attr_p %v, got %v", 65.86, first.NIncomeAttrP)
	}

	second := items[1]
	if second.EndDate != "20180630" {
		t.Errorf("expected end_date %q, got %q", "20180630", second.EndDate)
	}
	if second.TotalRevenue != 1234.56 {
		t.Errorf("expected total_revenue %v, got %v", 1234.56, second.TotalRevenue)
	}
}

func TestStockIncomeStatementAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","f_ann_date","end_date","report_type","comp_type","end_type","basic_eps","diluted_eps","total_revenue","revenue","int_income","prem_earned","comm_income","n_commis_income","n_oth_income","n_oth_b_income","prem_income","out_prem","une_prem_reser","reins_income","n_sec_tb_income","n_sec_uw_income","n_asset_mg_income","oth_b_income","fv_value_chg_gain","invest_income","ass_invest_income","forex_gain","total_cogs","oper_cost","int_exp","comm_exp","biz_tax_surchg","sell_exp","admin_exp","fin_exp","assets_impair_loss","prem_refund","compens_payout","reser_insur_liab","div_payt","reins_exp","oper_exp","compens_payout_refu","insur_reser_refu","reins_cost_refund","other_bus_cost","operate_profit","non_oper_income","non_oper_exp","nca_disploss","total_profit","income_tax","n_income","n_income_attr_p","minority_gain","oth_compr_income","t_compr_income","compr_inc_attr_p","compr_inc_attr_m_s","ebit","ebitda","insurance_exp","undist_profit","distable_profit","rd_exp","fin_exp_int_exp","fin_exp_int_inc","transfer_surplus_rese","transfer_housing_imprest","transfer_oth","adj_lossgain","withdra_legal_surplus","withdra_legal_pubfund","withdra_biz_devfund","withdra_rese_fund","withdra_oth_ersu","workers_welfare","distr_profit_shrhder","prfshare_payable_dvd","comshare_payable_dvd","capit_comstock_div","net_after_nr_lp_correct","credit_impa_loss","net_expo_hedging_benefits","oth_impair_loss_assets","total_opcost","amodcost_fin_assets","oth_income","asset_disp_income","continued_net_profit","end_net_profit","update_flag"],"items":[["ts_code","ann_date","f_ann_date","end_date","report_type","comp_type","end_type",8.5,9.5,10.5,11.5,12.5,13.5,14.5,15.5,16.5,17.5,18.5,19.5,20.5,21.5,22.5,23.5,24.5,25.5,26.5,27.5,28.5,29.5,30.5,31.5,32.5,33.5,34.5,35.5,36.5,37.5,38.5,39.5,40.5,41.5,42.5,43.5,44.5,45.5,46.5,47.5,48.5,49.5,50.5,51.5,52.5,53.5,54.5,55.5,56.5,57.5,58.5,59.5,60.5,61.5,62.5,63.5,64.5,65.5,66.5,67.5,68.5,69.5,70.5,71.5,72.5,73.5,74.5,75.5,76.5,77.5,78.5,79.5,80.5,81.5,82.5,83.5,84.5,85.5,86.5,87.5,88.5,89.5,90.5,91.5,92.5,93.5,"update_flag"]]}}`))
	})

	items, err := api.IncomeStatement(context.Background(), &StockIncomeStatementParams{
		TSCode: "600000.SH",
		Fields: stockIncomeStatementFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,ann_date,f_ann_date,end_date,report_type,comp_type,end_type,basic_eps,diluted_eps,total_revenue,revenue,int_income,prem_earned,comm_income,n_commis_income,n_oth_income,n_oth_b_income,prem_income,out_prem,une_prem_reser,reins_income,n_sec_tb_income,n_sec_uw_income,n_asset_mg_income,oth_b_income,fv_value_chg_gain,invest_income,ass_invest_income,forex_gain,total_cogs,oper_cost,int_exp,comm_exp,biz_tax_surchg,sell_exp,admin_exp,fin_exp,assets_impair_loss,prem_refund,compens_payout,reser_insur_liab,div_payt,reins_exp,oper_exp,compens_payout_refu,insur_reser_refu,reins_cost_refund,other_bus_cost,operate_profit,non_oper_income,non_oper_exp,nca_disploss,total_profit,income_tax,n_income,n_income_attr_p,minority_gain,oth_compr_income,t_compr_income,compr_inc_attr_p,compr_inc_attr_m_s,ebit,ebitda,insurance_exp,undist_profit,distable_profit,rd_exp,fin_exp_int_exp,fin_exp_int_inc,transfer_surplus_rese,transfer_housing_imprest,transfer_oth,adj_lossgain,withdra_legal_surplus,withdra_legal_pubfund,withdra_biz_devfund,withdra_rese_fund,withdra_oth_ersu,workers_welfare,distr_profit_shrhder,prfshare_payable_dvd,comshare_payable_dvd,capit_comstock_div,net_after_nr_lp_correct,credit_impa_loss,net_expo_hedging_benefits,oth_impair_loss_assets,total_opcost,amodcost_fin_assets,oth_income,asset_disp_income,continued_net_profit,end_net_profit,update_flag"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockIncomeStatementItem{
		TSCode:                 "ts_code",
		AnnDate:                "ann_date",
		FAnnDate:               "f_ann_date",
		EndDate:                "end_date",
		ReportType:             "report_type",
		CompType:               "comp_type",
		EndType:                "end_type",
		BasicEPS:               8.5,
		DilutedEPS:             9.5,
		TotalRevenue:           10.5,
		Revenue:                11.5,
		IntIncome:              12.5,
		PremEarned:             13.5,
		CommIncome:             14.5,
		NCommisIncome:          15.5,
		NOthIncome:             16.5,
		NOthBIncome:            17.5,
		PremIncome:             18.5,
		OutPrem:                19.5,
		UnePremReser:           20.5,
		ReinsIncome:            21.5,
		NSecTbIncome:           22.5,
		NSecUwIncome:           23.5,
		NAssetMgIncome:         24.5,
		OthBIncome:             25.5,
		FvValueChgGain:         26.5,
		InvestIncome:           27.5,
		AssInvestIncome:        28.5,
		ForexGain:              29.5,
		TotalCogs:              30.5,
		OperCost:               31.5,
		IntExp:                 32.5,
		CommExp:                33.5,
		BizTaxSurchg:           34.5,
		SellExp:                35.5,
		AdminExp:               36.5,
		FinExp:                 37.5,
		AssetsImpairLoss:       38.5,
		PremRefund:             39.5,
		CompensPayout:          40.5,
		ReserInsurLiab:         41.5,
		DivPayt:                42.5,
		ReinsExp:               43.5,
		OperExp:                44.5,
		CompensPayoutRefu:      45.5,
		InsurReserRefu:         46.5,
		ReinsCostRefund:        47.5,
		OtherBusCost:           48.5,
		OperateProfit:          49.5,
		NonOperIncome:          50.5,
		NonOperExp:             51.5,
		NcaDisploss:            52.5,
		TotalProfit:            53.5,
		IncomeTax:              54.5,
		NIncome:                55.5,
		NIncomeAttrP:           56.5,
		MinorityGain:           57.5,
		OthComprIncome:         58.5,
		TComprIncome:           59.5,
		ComprIncAttrP:          60.5,
		ComprIncAttrMS:         61.5,
		EBIT:                   62.5,
		EBITDA:                 63.5,
		InsuranceExp:           64.5,
		UndistProfit:           65.5,
		DistableProfit:         66.5,
		RdExp:                  67.5,
		FinExpIntExp:           68.5,
		FinExpIntInc:           69.5,
		TransferSurplusRese:    70.5,
		TransferHousingImprest: 71.5,
		TransferOth:            72.5,
		AdjLossgain:            73.5,
		WithdraLegalSurplus:    74.5,
		WithdraLegalPubfund:    75.5,
		WithdraBizDevfund:      76.5,
		WithdraReseFund:        77.5,
		WithdraOthErsu:         78.5,
		WorkersWelfare:         79.5,
		DistrProfitShrhder:     80.5,
		PrfsharePayableDvd:     81.5,
		ComsharePayableDvd:     82.5,
		CapitComstockDiv:       83.5,
		NetAfterNrLpCorrect:    84.5,
		CreditImpaLoss:         85.5,
		NetExpoHedgingBenefits: 86.5,
		OthImpairLossAssets:    87.5,
		TotalOpcost:            88.5,
		AmodcostFinAssets:      89.5,
		OthIncome:              90.5,
		AssetDispIncome:        91.5,
		ContinuedNetProfit:     92.5,
		EndNetProfit:           93.5,
		UpdateFlag:             "update_flag",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockIncomeStatementAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.IncomeStatement(context.Background(), &StockIncomeStatementParams{TSCode: "600000.SH"})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockIncomeStatementWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.IncomeStatement(context.Background(), &StockIncomeStatementParams{TSCode: "600000.SH"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockIncomeStatementAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.IncomeStatement(context.Background(), &StockIncomeStatementParams{
		TSCode:     "600000.SH",
		AnnDate:    "20180502",
		FAnnDate:   "20180502",
		StartDate:  "20180101",
		EndDate:    "20180730",
		Period:     "20180331",
		ReportType: StockFinancialReportTypeMerged,
		CompType:   StockFinancialCompanyTypeBank,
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
		"f_ann_date":  "20180502",
		"start_date":  "20180101",
		"end_date":    "20180730",
		"period":      "20180331",
		"report_type": "1",
		"comp_type":   "2",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockIncomeStatementInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockIncomeStatementParams
	}{
		{"no parameter", nil},
		{"missing ts_code", &StockIncomeStatementParams{Period: "20180331"}},
		{"ts_code without suffix", &StockIncomeStatementParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockIncomeStatementParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockIncomeStatementParams{TSCode: "600000.SH, 600036.SH"}},
		{"ann_date with dashes", &StockIncomeStatementParams{TSCode: "600000.SH", AnnDate: "2018-05-02"}},
		{"ann_date out of the calendar", &StockIncomeStatementParams{TSCode: "600000.SH", AnnDate: "20180532"}},
		{"f_ann_date with dashes", &StockIncomeStatementParams{TSCode: "600000.SH", FAnnDate: "2018-05-02"}},
		{"f_ann_date out of the calendar", &StockIncomeStatementParams{TSCode: "600000.SH", FAnnDate: "20180532"}},
		{"start_date with dashes", &StockIncomeStatementParams{TSCode: "600000.SH", StartDate: "2018-01-01"}},
		{"start_date out of the calendar", &StockIncomeStatementParams{TSCode: "600000.SH", StartDate: "20180132"}},
		{"end_date with dashes", &StockIncomeStatementParams{TSCode: "600000.SH", EndDate: "2018-07-30"}},
		{"end_date out of the calendar", &StockIncomeStatementParams{TSCode: "600000.SH", EndDate: "20180732"}},
		{"period with dashes", &StockIncomeStatementParams{TSCode: "600000.SH", Period: "2018-03-31"}},
		{"period out of the calendar", &StockIncomeStatementParams{TSCode: "600000.SH", Period: "20180332"}},
		{"unknown report_type", &StockIncomeStatementParams{TSCode: "600000.SH", ReportType: "13"}},
		{"unknown comp_type", &StockIncomeStatementParams{TSCode: "600000.SH", CompType: "5"}},
		{"unknown field", &StockIncomeStatementParams{TSCode: "600000.SH", Fields: []string{StockIncomeStatementFieldRevenue, "gross_margin"}}},
		{"empty field", &StockIncomeStatementParams{TSCode: "600000.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.IncomeStatement(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockIncomeStatementInvalidRequestOption(t *testing.T) {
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

	params := &StockIncomeStatementParams{TSCode: "600000.SH"}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.IncomeStatement(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockIncomeStatementDoesNotPaginate(t *testing.T) {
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

	if _, err := api.IncomeStatement(context.Background(), &StockIncomeStatementParams{TSCode: "600000.SH"}, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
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

func TestStockIncomeStatementDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","basic_eps"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.IncomeStatement(context.Background(), &StockIncomeStatementParams{TSCode: "600000.SH"})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockIncomeStatementParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockIncomeStatementParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockIncomeStatementParams{
				TSCode:     "600000.SH",
				AnnDate:    "20180502",
				FAnnDate:   "20180502",
				StartDate:  "20180101",
				EndDate:    "20180730",
				Period:     "20180331",
				ReportType: StockFinancialReportTypeSingleQuarter,
				CompType:   StockFinancialCompanyTypeInsurance,
				Fields:     []string{StockIncomeStatementFieldRevenue, StockIncomeStatementFieldNIncome},
			},
			want: `{"ts_code":"600000.SH","ann_date":"20180502","f_ann_date":"20180502","start_date":"20180101","end_date":"20180730","period":"20180331","report_type":"2","comp_type":"3"}`,
		},
		{
			name:   "no parameter",
			params: StockIncomeStatementParams{},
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
