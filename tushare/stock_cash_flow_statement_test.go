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

func TestStockCashFlowStatement(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","end_date","net_profit","n_cashflow_act"],"items":[["600000.SH","20180502","20180331",1218.75,65.86],["600000.SH","20180830","20180630",1234.56,70.12]]}}`))
	})

	items, err := api.CashFlowStatement(context.Background(), &StockCashFlowStatementParams{
		TSCode: "600000.SH",
		Fields: []string{
			StockCashFlowStatementFieldTSCode,
			StockCashFlowStatementFieldAnnDate,
			StockCashFlowStatementFieldEndDate,
			StockCashFlowStatementFieldNetProfit,
			StockCashFlowStatementFieldNCashflowAct,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "cashflow" {
		t.Fatalf("expected api_name %q, got %v", "cashflow", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,ann_date,end_date,net_profit,n_cashflow_act" {
		t.Fatalf("expected fields %q, got %v", "ts_code,ann_date,end_date,net_profit,n_cashflow_act", got)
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
	if first.NetProfit != 1218.75 {
		t.Errorf("expected net_profit %v, got %v", 1218.75, first.NetProfit)
	}
	if first.NCashflowAct != 65.86 {
		t.Errorf("expected n_cashflow_act %v, got %v", 65.86, first.NCashflowAct)
	}

	second := items[1]
	if second.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", second.TSCode)
	}
	if second.AnnDate != "20180830" {
		t.Errorf("expected ann_date %q, got %q", "20180830", second.AnnDate)
	}
	if second.EndDate != "20180630" {
		t.Errorf("expected end_date %q, got %q", "20180630", second.EndDate)
	}
	if second.NetProfit != 1234.56 {
		t.Errorf("expected net_profit %v, got %v", 1234.56, second.NetProfit)
	}
	if second.NCashflowAct != 70.12 {
		t.Errorf("expected n_cashflow_act %v, got %v", 70.12, second.NCashflowAct)
	}
}

func TestStockCashFlowStatementAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","f_ann_date","end_date","comp_type","report_type","end_type","net_profit","finan_exp","c_fr_sale_sg","recp_tax_rends","n_depos_incr_fi","n_incr_loans_cb","n_inc_borr_oth_fi","prem_fr_orig_contr","n_incr_insured_dep","n_reinsur_prem","n_incr_disp_tfa","ifc_cash_incr","n_incr_disp_faas","n_incr_loans_oth_bank","n_cap_incr_repur","c_fr_oth_operate_a","c_inf_fr_operate_a","c_paid_goods_s","c_paid_to_for_empl","c_paid_for_taxes","n_incr_clt_loan_adv","n_incr_dep_cbob","c_pay_claims_orig_inco","pay_handling_chrg","pay_comm_insur_plcy","oth_cash_pay_oper_act","st_cash_out_act","n_cashflow_act","oth_recp_ral_inv_act","c_disp_withdrwl_invest","c_recp_return_invest","n_recp_disp_fiolta","n_recp_disp_sobu","stot_inflows_inv_act","c_pay_acq_const_fiolta","c_paid_invest","n_disp_subs_oth_biz","oth_pay_ral_inv_act","n_incr_pledge_loan","stot_out_inv_act","n_cashflow_inv_act","c_recp_borrow","proc_issue_bonds","oth_cash_recp_ral_fnc_act","stot_cash_in_fnc_act","free_cashflow","c_prepay_amt_borr","c_pay_dist_dpcp_int_exp","incl_dvd_profit_paid_sc_ms","oth_cashpay_ral_fnc_act","stot_cashout_fnc_act","n_cash_flows_fnc_act","eff_fx_flu_cash","n_incr_cash_cash_equ","c_cash_equ_beg_period","c_cash_equ_end_period","c_recp_cap_contrib","incl_cash_rec_saims","uncon_invest_loss","prov_depr_assets","depr_fa_coga_dpba","amort_intang_assets","lt_amort_deferred_exp","decr_deferred_exp","incr_acc_exp","loss_disp_fiolta","loss_scr_fa","loss_fv_chg","invest_loss","decr_def_inc_tax_assets","incr_def_inc_tax_liab","decr_inventories","decr_oper_payable","incr_oper_payable","others","im_net_cashflow_oper_act","conv_debt_into_cap","conv_copbonds_due_within_1y","fa_fnc_leases","im_n_incr_cash_equ","net_dism_capital_add","net_cash_rece_sec","credit_impa_loss","use_right_asset_dep","oth_loss_asset","end_bal_cash","beg_bal_cash","end_bal_cash_equ","beg_bal_cash_equ","update_flag"],"items":[["ts_code","ann_date","f_ann_date","end_date","comp_type","report_type","end_type",8.5,9.5,10.5,11.5,12.5,13.5,14.5,15.5,16.5,17.5,18.5,19.5,20.5,21.5,22.5,23.5,24.5,25.5,26.5,27.5,28.5,29.5,30.5,31.5,32.5,33.5,34.5,35.5,36.5,37.5,38.5,39.5,40.5,41.5,42.5,43.5,44.5,45.5,46.5,47.5,48.5,49.5,50.5,51.5,52.5,53.5,54.5,55.5,56.5,57.5,58.5,59.5,60.5,61.5,62.5,63.5,64.5,65.5,66.5,67.5,68.5,69.5,70.5,71.5,72.5,73.5,74.5,75.5,76.5,77.5,78.5,79.5,80.5,81.5,82.5,83.5,84.5,85.5,86.5,87.5,88.5,89.5,90.5,91.5,92.5,93.5,94.5,95.5,96.5,"update_flag"]]}}`))
	})

	items, err := api.CashFlowStatement(context.Background(), &StockCashFlowStatementParams{
		TSCode: "600000.SH",
		Fields: StockCashFlowStatementFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,ann_date,f_ann_date,end_date,comp_type,report_type,end_type,net_profit,finan_exp,c_fr_sale_sg,recp_tax_rends,n_depos_incr_fi,n_incr_loans_cb,n_inc_borr_oth_fi,prem_fr_orig_contr,n_incr_insured_dep,n_reinsur_prem,n_incr_disp_tfa,ifc_cash_incr,n_incr_disp_faas,n_incr_loans_oth_bank,n_cap_incr_repur,c_fr_oth_operate_a,c_inf_fr_operate_a,c_paid_goods_s,c_paid_to_for_empl,c_paid_for_taxes,n_incr_clt_loan_adv,n_incr_dep_cbob,c_pay_claims_orig_inco,pay_handling_chrg,pay_comm_insur_plcy,oth_cash_pay_oper_act,st_cash_out_act,n_cashflow_act,oth_recp_ral_inv_act,c_disp_withdrwl_invest,c_recp_return_invest,n_recp_disp_fiolta,n_recp_disp_sobu,stot_inflows_inv_act,c_pay_acq_const_fiolta,c_paid_invest,n_disp_subs_oth_biz,oth_pay_ral_inv_act,n_incr_pledge_loan,stot_out_inv_act,n_cashflow_inv_act,c_recp_borrow,proc_issue_bonds,oth_cash_recp_ral_fnc_act,stot_cash_in_fnc_act,free_cashflow,c_prepay_amt_borr,c_pay_dist_dpcp_int_exp,incl_dvd_profit_paid_sc_ms,oth_cashpay_ral_fnc_act,stot_cashout_fnc_act,n_cash_flows_fnc_act,eff_fx_flu_cash,n_incr_cash_cash_equ,c_cash_equ_beg_period,c_cash_equ_end_period,c_recp_cap_contrib,incl_cash_rec_saims,uncon_invest_loss,prov_depr_assets,depr_fa_coga_dpba,amort_intang_assets,lt_amort_deferred_exp,decr_deferred_exp,incr_acc_exp,loss_disp_fiolta,loss_scr_fa,loss_fv_chg,invest_loss,decr_def_inc_tax_assets,incr_def_inc_tax_liab,decr_inventories,decr_oper_payable,incr_oper_payable,others,im_net_cashflow_oper_act,conv_debt_into_cap,conv_copbonds_due_within_1y,fa_fnc_leases,im_n_incr_cash_equ,net_dism_capital_add,net_cash_rece_sec,credit_impa_loss,use_right_asset_dep,oth_loss_asset,end_bal_cash,beg_bal_cash,end_bal_cash_equ,beg_bal_cash_equ,update_flag"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockCashFlowStatementItem{
		TSCode:                  "ts_code",
		AnnDate:                 "ann_date",
		FAnnDate:                "f_ann_date",
		EndDate:                 "end_date",
		CompType:                "comp_type",
		ReportType:              "report_type",
		EndType:                 "end_type",
		NetProfit:               8.5,
		FinanExp:                9.5,
		CFrSaleSg:               10.5,
		RecpTaxRends:            11.5,
		NDeposIncrFi:            12.5,
		NIncrLoansCb:            13.5,
		NIncBorrOthFi:           14.5,
		PremFrOrigContr:         15.5,
		NIncrInsuredDep:         16.5,
		NReinsurPrem:            17.5,
		NIncrDispTfa:            18.5,
		IfcCashIncr:             19.5,
		NIncrDispFaas:           20.5,
		NIncrLoansOthBank:       21.5,
		NCapIncrRepur:           22.5,
		CFrOthOperateA:          23.5,
		CInfFrOperateA:          24.5,
		CPaidGoodsS:             25.5,
		CPaidToForEmpl:          26.5,
		CPaidForTaxes:           27.5,
		NIncrCltLoanAdv:         28.5,
		NIncrDepCbob:            29.5,
		CPayClaimsOrigInco:      30.5,
		PayHandlingChrg:         31.5,
		PayCommInsurPlcy:        32.5,
		OthCashPayOperAct:       33.5,
		StCashOutAct:            34.5,
		NCashflowAct:            35.5,
		OthRecpRalInvAct:        36.5,
		CDispWithdrwlInvest:     37.5,
		CRecpReturnInvest:       38.5,
		NRecpDispFiolta:         39.5,
		NRecpDispSobu:           40.5,
		StotInflowsInvAct:       41.5,
		CPayAcqConstFiolta:      42.5,
		CPaidInvest:             43.5,
		NDispSubsOthBiz:         44.5,
		OthPayRalInvAct:         45.5,
		NIncrPledgeLoan:         46.5,
		StotOutInvAct:           47.5,
		NCashflowInvAct:         48.5,
		CRecpBorrow:             49.5,
		ProcIssueBonds:          50.5,
		OthCashRecpRalFncAct:    51.5,
		StotCashInFncAct:        52.5,
		FreeCashflow:            53.5,
		CPrepayAmtBorr:          54.5,
		CPayDistDpcpIntExp:      55.5,
		InclDvdProfitPaidScMs:   56.5,
		OthCashpayRalFncAct:     57.5,
		StotCashoutFncAct:       58.5,
		NCashFlowsFncAct:        59.5,
		EffFxFluCash:            60.5,
		NIncrCashCashEqu:        61.5,
		CCashEquBegPeriod:       62.5,
		CCashEquEndPeriod:       63.5,
		CRecpCapContrib:         64.5,
		InclCashRecSaims:        65.5,
		UnconInvestLoss:         66.5,
		ProvDeprAssets:          67.5,
		DeprFaCogaDpba:          68.5,
		AmortIntangAssets:       69.5,
		LtAmortDeferredExp:      70.5,
		DecrDeferredExp:         71.5,
		IncrAccExp:              72.5,
		LossDispFiolta:          73.5,
		LossScrFa:               74.5,
		LossFvChg:               75.5,
		InvestLoss:              76.5,
		DecrDefIncTaxAssets:     77.5,
		IncrDefIncTaxLiab:       78.5,
		DecrInventories:         79.5,
		DecrOperPayable:         80.5,
		IncrOperPayable:         81.5,
		Others:                  82.5,
		ImNetCashflowOperAct:    83.5,
		ConvDebtIntoCap:         84.5,
		ConvCopbondsDueWithin1y: 85.5,
		FaFncLeases:             86.5,
		ImNIncrCashEqu:          87.5,
		NetDismCapitalAdd:       88.5,
		NetCashReceSec:          89.5,
		CreditImpaLoss:          90.5,
		UseRightAssetDep:        91.5,
		OthLossAsset:            92.5,
		EndBalCash:              93.5,
		BegBalCash:              94.5,
		EndBalCashEqu:           95.5,
		BegBalCashEqu:           96.5,
		UpdateFlag:              "update_flag",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockCashFlowStatementAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.CashFlowStatement(context.Background(), &StockCashFlowStatementParams{
		TSCode: "600000.SH",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockCashFlowStatementWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.CashFlowStatement(context.Background(), &StockCashFlowStatementParams{
		TSCode: "600000.SH",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockCashFlowStatementAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.CashFlowStatement(context.Background(), &StockCashFlowStatementParams{
		TSCode:     "600000.SH",
		AnnDate:    "20180502",
		FAnnDate:   "20180502",
		StartDate:  "20180101",
		EndDate:    "20180730",
		Period:     "20180331",
		ReportType: StockFinancialReportTypeMerged,
		CompType:   StockFinancialCompanyTypeBank,
		IsCalc:     1,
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
		"is_calc":     float64(1),
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockCashFlowStatementInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockCashFlowStatementParams
	}{
		{"no parameter", nil},
		{"missing ts_code", &StockCashFlowStatementParams{}},
		{"ts_code without suffix", &StockCashFlowStatementParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockCashFlowStatementParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockCashFlowStatementParams{TSCode: "600000.SH, 600036.SH"}},
		{"ann_date with dashes", &StockCashFlowStatementParams{TSCode: "600000.SH", AnnDate: "2018-05-02"}},
		{"ann_date out of the calendar", &StockCashFlowStatementParams{TSCode: "600000.SH", AnnDate: "20180532"}},
		{"f_ann_date with dashes", &StockCashFlowStatementParams{TSCode: "600000.SH", FAnnDate: "2018-05-02"}},
		{"f_ann_date out of the calendar", &StockCashFlowStatementParams{TSCode: "600000.SH", FAnnDate: "20180532"}},
		{"start_date with dashes", &StockCashFlowStatementParams{TSCode: "600000.SH", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockCashFlowStatementParams{TSCode: "600000.SH", StartDate: "20180532"}},
		{"end_date with dashes", &StockCashFlowStatementParams{TSCode: "600000.SH", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockCashFlowStatementParams{TSCode: "600000.SH", EndDate: "20180532"}},
		{"period with dashes", &StockCashFlowStatementParams{TSCode: "600000.SH", Period: "2018-05-02"}},
		{"period out of the calendar", &StockCashFlowStatementParams{TSCode: "600000.SH", Period: "20180532"}},
		{"unknown report_type", &StockCashFlowStatementParams{TSCode: "600000.SH", ReportType: "13"}},
		{"unknown comp_type", &StockCashFlowStatementParams{TSCode: "600000.SH", CompType: "5"}},
		{"unknown field", &StockCashFlowStatementParams{TSCode: "600000.SH", Fields: []string{StockCashFlowStatementFieldTSCode, "gross_margin"}}},
		{"empty field", &StockCashFlowStatementParams{TSCode: "600000.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.CashFlowStatement(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockCashFlowStatementInvalidRequestOption(t *testing.T) {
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

	params := &StockCashFlowStatementParams{
		TSCode: "600000.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.CashFlowStatement(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockCashFlowStatementDoesNotPaginate(t *testing.T) {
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

	if _, err := api.CashFlowStatement(context.Background(), &StockCashFlowStatementParams{
		TSCode: "600000.SH",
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

func TestStockCashFlowStatementDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","net_profit"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.CashFlowStatement(context.Background(), &StockCashFlowStatementParams{
		TSCode: "600000.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockCashFlowStatementParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockCashFlowStatementParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockCashFlowStatementParams{
				TSCode:     "600000.SH",
				AnnDate:    "20180502",
				FAnnDate:   "20180502",
				StartDate:  "20180101",
				EndDate:    "20180730",
				Period:     "20180331",
				ReportType: StockFinancialReportTypeMerged,
				CompType:   StockFinancialCompanyTypeBank,
				IsCalc:     1,
			},
			want: `{"ts_code":"600000.SH","ann_date":"20180502","f_ann_date":"20180502","start_date":"20180101","end_date":"20180730","period":"20180331","report_type":"1","comp_type":"2","is_calc":1}`,
		},
		{
			name:   "no parameter",
			params: StockCashFlowStatementParams{},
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
