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

func TestStockBalanceSheet(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","end_date","total_assets","total_liab"],"items":[["600000.SH","20180502","20180331",6047.75,5368.12],["600000.SH","20180830","20180630",6123.45,5400.01]]}}`))
	})

	items, err := api.BalanceSheet(context.Background(), &StockBalanceSheetParams{
		TSCode: "600000.SH",
		Fields: []string{
			StockBalanceSheetFieldTSCode,
			StockBalanceSheetFieldAnnDate,
			StockBalanceSheetFieldEndDate,
			StockBalanceSheetFieldTotalAssets,
			StockBalanceSheetFieldTotalLiab,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "balancesheet" {
		t.Fatalf("expected api_name %q, got %v", "balancesheet", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,ann_date,end_date,total_assets,total_liab" {
		t.Fatalf("expected fields %q, got %v", "ts_code,ann_date,end_date,total_assets,total_liab", got)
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
	if first.TotalAssets != 6047.75 {
		t.Errorf("expected total_assets %v, got %v", 6047.75, first.TotalAssets)
	}
	if first.TotalLiab != 5368.12 {
		t.Errorf("expected total_liab %v, got %v", 5368.12, first.TotalLiab)
	}

	second := items[1]
	if second.EndDate != "20180630" {
		t.Errorf("expected end_date %q, got %q", "20180630", second.EndDate)
	}
	if second.TotalAssets != 6123.45 {
		t.Errorf("expected total_assets %v, got %v", 6123.45, second.TotalAssets)
	}
}

func TestStockBalanceSheetAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","f_ann_date","end_date","report_type","comp_type","end_type","total_share","cap_rese","undistr_porfit","surplus_rese","special_rese","money_cap","trad_asset","notes_receiv","accounts_receiv","oth_receiv","prepayment","div_receiv","int_receiv","inventories","amor_exp","nca_within_1y","sett_rsrv","loanto_oth_bank_fi","premium_receiv","reinsur_receiv","reinsur_res_receiv","pur_resale_fa","oth_cur_assets","total_cur_assets","fa_avail_for_sale","htm_invest","lt_eqt_invest","invest_real_estate","time_deposits","oth_assets","lt_rec","fix_assets","cip","const_materials","fixed_assets_disp","produc_bio_assets","oil_and_gas_assets","intan_assets","r_and_d","goodwill","lt_amor_exp","defer_tax_assets","decr_in_disbur","oth_nca","total_nca","cash_reser_cb","depos_in_oth_bfi","prec_metals","deriv_assets","rr_reins_une_prem","rr_reins_outstd_cla","rr_reins_lins_liab","rr_reins_lthins_liab","refund_depos","ph_pledge_loans","refund_cap_depos","indep_acct_assets","client_depos","client_prov","transac_seat_fee","invest_as_receiv","total_assets","lt_borr","st_borr","cb_borr","depos_ib_deposits","loan_oth_bank","trading_fl","notes_payable","acct_payable","adv_receipts","sold_for_repur_fa","comm_payable","payroll_payable","taxes_payable","int_payable","div_payable","oth_payable","acc_exp","deferred_inc","st_bonds_payable","payable_to_reinsurer","rsrv_insur_cont","acting_trading_sec","acting_uw_sec","non_cur_liab_due_1y","oth_cur_liab","total_cur_liab","bond_payable","lt_payable","specific_payables","estimated_liab","defer_tax_liab","defer_inc_non_cur_liab","oth_ncl","total_ncl","depos_oth_bfi","deriv_liab","depos","agency_bus_liab","oth_liab","prem_receiv_adva","depos_received","ph_invest","reser_une_prem","reser_outstd_claims","reser_lins_liab","reser_lthins_liab","indept_acc_liab","pledge_borr","indem_payable","policy_div_payable","total_liab","treasury_share","ordin_risk_reser","forex_differ","invest_loss_unconf","minority_int","total_hldr_eqy_exc_min_int","total_hldr_eqy_inc_min_int","total_liab_hldr_eqy","lt_payroll_payable","oth_comp_income","oth_eqt_tools","oth_eqt_tools_p_shr","lending_funds","acc_receivable","st_fin_payable","payables","hfs_assets","hfs_sales","cost_fin_assets","fair_value_fin_assets","cip_total","oth_pay_total","long_pay_total","debt_invest","oth_debt_invest","oth_eq_invest","oth_illiq_fin_assets","oth_eq_ppbond","receiv_financing","use_right_assets","lease_liab","contract_assets","contract_liab","accounts_receiv_bill","accounts_pay","oth_rcv_total","fix_assets_total","update_flag"],"items":[["ts_code","ann_date","f_ann_date","end_date","report_type","comp_type","end_type",8.5,9.5,10.5,11.5,12.5,13.5,14.5,15.5,16.5,17.5,18.5,19.5,20.5,21.5,22.5,23.5,24.5,25.5,26.5,27.5,28.5,29.5,30.5,31.5,32.5,33.5,34.5,35.5,36.5,37.5,38.5,39.5,40.5,41.5,42.5,43.5,44.5,45.5,46.5,47.5,48.5,49.5,50.5,51.5,52.5,53.5,54.5,55.5,56.5,57.5,58.5,59.5,60.5,61.5,62.5,63.5,64.5,65.5,66.5,67.5,68.5,69.5,70.5,71.5,72.5,73.5,74.5,75.5,76.5,77.5,78.5,79.5,80.5,81.5,82.5,83.5,84.5,85.5,86.5,87.5,88.5,89.5,90.5,91.5,92.5,93.5,94.5,95.5,96.5,97.5,98.5,99.5,100.5,101.5,102.5,103.5,104.5,105.5,106.5,107.5,108.5,109.5,110.5,111.5,112.5,113.5,114.5,115.5,116.5,117.5,118.5,119.5,120.5,121.5,122.5,123.5,124.5,125.5,126.5,127.5,128.5,129.5,130.5,131.5,132.5,133.5,134.5,135.5,136.5,137.5,138.5,139.5,140.5,141.5,142.5,143.5,144.5,145.5,146.5,147.5,148.5,149.5,150.5,151.5,152.5,153.5,154.5,155.5,156.5,157.5,"update_flag"]]}}`))
	})

	items, err := api.BalanceSheet(context.Background(), &StockBalanceSheetParams{
		TSCode: "600000.SH",
		Fields: stockBalanceSheetFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,ann_date,f_ann_date,end_date,report_type,comp_type,end_type,total_share,cap_rese,undistr_porfit,surplus_rese,special_rese,money_cap,trad_asset,notes_receiv,accounts_receiv,oth_receiv,prepayment,div_receiv,int_receiv,inventories,amor_exp,nca_within_1y,sett_rsrv,loanto_oth_bank_fi,premium_receiv,reinsur_receiv,reinsur_res_receiv,pur_resale_fa,oth_cur_assets,total_cur_assets,fa_avail_for_sale,htm_invest,lt_eqt_invest,invest_real_estate,time_deposits,oth_assets,lt_rec,fix_assets,cip,const_materials,fixed_assets_disp,produc_bio_assets,oil_and_gas_assets,intan_assets,r_and_d,goodwill,lt_amor_exp,defer_tax_assets,decr_in_disbur,oth_nca,total_nca,cash_reser_cb,depos_in_oth_bfi,prec_metals,deriv_assets,rr_reins_une_prem,rr_reins_outstd_cla,rr_reins_lins_liab,rr_reins_lthins_liab,refund_depos,ph_pledge_loans,refund_cap_depos,indep_acct_assets,client_depos,client_prov,transac_seat_fee,invest_as_receiv,total_assets,lt_borr,st_borr,cb_borr,depos_ib_deposits,loan_oth_bank,trading_fl,notes_payable,acct_payable,adv_receipts,sold_for_repur_fa,comm_payable,payroll_payable,taxes_payable,int_payable,div_payable,oth_payable,acc_exp,deferred_inc,st_bonds_payable,payable_to_reinsurer,rsrv_insur_cont,acting_trading_sec,acting_uw_sec,non_cur_liab_due_1y,oth_cur_liab,total_cur_liab,bond_payable,lt_payable,specific_payables,estimated_liab,defer_tax_liab,defer_inc_non_cur_liab,oth_ncl,total_ncl,depos_oth_bfi,deriv_liab,depos,agency_bus_liab,oth_liab,prem_receiv_adva,depos_received,ph_invest,reser_une_prem,reser_outstd_claims,reser_lins_liab,reser_lthins_liab,indept_acc_liab,pledge_borr,indem_payable,policy_div_payable,total_liab,treasury_share,ordin_risk_reser,forex_differ,invest_loss_unconf,minority_int,total_hldr_eqy_exc_min_int,total_hldr_eqy_inc_min_int,total_liab_hldr_eqy,lt_payroll_payable,oth_comp_income,oth_eqt_tools,oth_eqt_tools_p_shr,lending_funds,acc_receivable,st_fin_payable,payables,hfs_assets,hfs_sales,cost_fin_assets,fair_value_fin_assets,cip_total,oth_pay_total,long_pay_total,debt_invest,oth_debt_invest,oth_eq_invest,oth_illiq_fin_assets,oth_eq_ppbond,receiv_financing,use_right_assets,lease_liab,contract_assets,contract_liab,accounts_receiv_bill,accounts_pay,oth_rcv_total,fix_assets_total,update_flag"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockBalanceSheetItem{
		TSCode:                "ts_code",
		AnnDate:               "ann_date",
		FAnnDate:              "f_ann_date",
		EndDate:               "end_date",
		ReportType:            "report_type",
		CompType:              "comp_type",
		EndType:               "end_type",
		TotalShare:            8.5,
		CapRese:               9.5,
		UndistrPorfit:         10.5,
		SurplusRese:           11.5,
		SpecialRese:           12.5,
		MoneyCap:              13.5,
		TradAsset:             14.5,
		NotesReceiv:           15.5,
		AccountsReceiv:        16.5,
		OthReceiv:             17.5,
		Prepayment:            18.5,
		DivReceiv:             19.5,
		IntReceiv:             20.5,
		Inventories:           21.5,
		AmorExp:               22.5,
		NcaWithin1y:           23.5,
		SettRsrv:              24.5,
		LoantoOthBankFi:       25.5,
		PremiumReceiv:         26.5,
		ReinsurReceiv:         27.5,
		ReinsurResReceiv:      28.5,
		PurResaleFa:           29.5,
		OthCurAssets:          30.5,
		TotalCurAssets:        31.5,
		FaAvailForSale:        32.5,
		HtmInvest:             33.5,
		LtEqtInvest:           34.5,
		InvestRealEstate:      35.5,
		TimeDeposits:          36.5,
		OthAssets:             37.5,
		LtRec:                 38.5,
		FixAssets:             39.5,
		Cip:                   40.5,
		ConstMaterials:        41.5,
		FixedAssetsDisp:       42.5,
		ProducBioAssets:       43.5,
		OilAndGasAssets:       44.5,
		IntanAssets:           45.5,
		RAndD:                 46.5,
		Goodwill:              47.5,
		LtAmorExp:             48.5,
		DeferTaxAssets:        49.5,
		DecrInDisbur:          50.5,
		OthNca:                51.5,
		TotalNca:              52.5,
		CashReserCb:           53.5,
		DeposInOthBfi:         54.5,
		PrecMetals:            55.5,
		DerivAssets:           56.5,
		RrReinsUnePrem:        57.5,
		RrReinsOutstdCla:      58.5,
		RrReinsLinsLiab:       59.5,
		RrReinsLthinsLiab:     60.5,
		RefundDepos:           61.5,
		PhPledgeLoans:         62.5,
		RefundCapDepos:        63.5,
		IndepAcctAssets:       64.5,
		ClientDepos:           65.5,
		ClientProv:            66.5,
		TransacSeatFee:        67.5,
		InvestAsReceiv:        68.5,
		TotalAssets:           69.5,
		LtBorr:                70.5,
		StBorr:                71.5,
		CbBorr:                72.5,
		DeposIbDeposits:       73.5,
		LoanOthBank:           74.5,
		TradingFl:             75.5,
		NotesPayable:          76.5,
		AcctPayable:           77.5,
		AdvReceipts:           78.5,
		SoldForRepurFa:        79.5,
		CommPayable:           80.5,
		PayrollPayable:        81.5,
		TaxesPayable:          82.5,
		IntPayable:            83.5,
		DivPayable:            84.5,
		OthPayable:            85.5,
		AccExp:                86.5,
		DeferredInc:           87.5,
		StBondsPayable:        88.5,
		PayableToReinsurer:    89.5,
		RsrvInsurCont:         90.5,
		ActingTradingSec:      91.5,
		ActingUwSec:           92.5,
		NonCurLiabDue1y:       93.5,
		OthCurLiab:            94.5,
		TotalCurLiab:          95.5,
		BondPayable:           96.5,
		LtPayable:             97.5,
		SpecificPayables:      98.5,
		EstimatedLiab:         99.5,
		DeferTaxLiab:          100.5,
		DeferIncNonCurLiab:    101.5,
		OthNcl:                102.5,
		TotalNcl:              103.5,
		DeposOthBfi:           104.5,
		DerivLiab:             105.5,
		Depos:                 106.5,
		AgencyBusLiab:         107.5,
		OthLiab:               108.5,
		PremReceivAdva:        109.5,
		DeposReceived:         110.5,
		PhInvest:              111.5,
		ReserUnePrem:          112.5,
		ReserOutstdClaims:     113.5,
		ReserLinsLiab:         114.5,
		ReserLthinsLiab:       115.5,
		IndeptAccLiab:         116.5,
		PledgeBorr:            117.5,
		IndemPayable:          118.5,
		PolicyDivPayable:      119.5,
		TotalLiab:             120.5,
		TreasuryShare:         121.5,
		OrdinRiskReser:        122.5,
		ForexDiffer:           123.5,
		InvestLossUnconf:      124.5,
		MinorityInt:           125.5,
		TotalHldrEqyExcMinInt: 126.5,
		TotalHldrEqyIncMinInt: 127.5,
		TotalLiabHldrEqy:      128.5,
		LtPayrollPayable:      129.5,
		OthCompIncome:         130.5,
		OthEqtTools:           131.5,
		OthEqtToolsPShr:       132.5,
		LendingFunds:          133.5,
		AccReceivable:         134.5,
		StFinPayable:          135.5,
		Payables:              136.5,
		HfsAssets:             137.5,
		HfsSales:              138.5,
		CostFinAssets:         139.5,
		FairValueFinAssets:    140.5,
		CipTotal:              141.5,
		OthPayTotal:           142.5,
		LongPayTotal:          143.5,
		DebtInvest:            144.5,
		OthDebtInvest:         145.5,
		OthEqInvest:           146.5,
		OthIlliqFinAssets:     147.5,
		OthEqPpbond:           148.5,
		ReceivFinancing:       149.5,
		UseRightAssets:        150.5,
		LeaseLiab:             151.5,
		ContractAssets:        152.5,
		ContractLiab:          153.5,
		AccountsReceivBill:    154.5,
		AccountsPay:           155.5,
		OthRcvTotal:           156.5,
		FixAssetsTotal:        157.5,
		UpdateFlag:            "update_flag",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockBalanceSheetAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.BalanceSheet(context.Background(), &StockBalanceSheetParams{TSCode: "600000.SH"})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockBalanceSheetWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.BalanceSheet(context.Background(), &StockBalanceSheetParams{TSCode: "600000.SH"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockBalanceSheetAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.BalanceSheet(context.Background(), &StockBalanceSheetParams{
		TSCode:     "600000.SH",
		AnnDate:    "20180502",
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

func TestStockBalanceSheetInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockBalanceSheetParams
	}{
		{"no parameter", nil},
		{"missing ts_code", &StockBalanceSheetParams{Period: "20180331"}},
		{"ts_code without suffix", &StockBalanceSheetParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockBalanceSheetParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockBalanceSheetParams{TSCode: "600000.SH, 600036.SH"}},
		{"ann_date with dashes", &StockBalanceSheetParams{TSCode: "600000.SH", AnnDate: "2018-05-02"}},
		{"ann_date out of the calendar", &StockBalanceSheetParams{TSCode: "600000.SH", AnnDate: "20180532"}},
		{"start_date with dashes", &StockBalanceSheetParams{TSCode: "600000.SH", StartDate: "2018-01-01"}},
		{"start_date out of the calendar", &StockBalanceSheetParams{TSCode: "600000.SH", StartDate: "20180132"}},
		{"end_date with dashes", &StockBalanceSheetParams{TSCode: "600000.SH", EndDate: "2018-07-30"}},
		{"end_date out of the calendar", &StockBalanceSheetParams{TSCode: "600000.SH", EndDate: "20180732"}},
		{"period with dashes", &StockBalanceSheetParams{TSCode: "600000.SH", Period: "2018-03-31"}},
		{"period out of the calendar", &StockBalanceSheetParams{TSCode: "600000.SH", Period: "20180332"}},
		{"unknown report_type", &StockBalanceSheetParams{TSCode: "600000.SH", ReportType: "13"}},
		{"unknown comp_type", &StockBalanceSheetParams{TSCode: "600000.SH", CompType: "5"}},
		{"unknown field", &StockBalanceSheetParams{TSCode: "600000.SH", Fields: []string{StockBalanceSheetFieldTotalAssets, "total_revenue"}}},
		{"empty field", &StockBalanceSheetParams{TSCode: "600000.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.BalanceSheet(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockBalanceSheetInvalidRequestOption(t *testing.T) {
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

	params := &StockBalanceSheetParams{TSCode: "600000.SH"}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.BalanceSheet(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockBalanceSheetDoesNotPaginate(t *testing.T) {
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

	if _, err := api.BalanceSheet(context.Background(), &StockBalanceSheetParams{TSCode: "600000.SH"}, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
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

func TestStockBalanceSheetDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","total_assets"],"items":[["600000.SH","6047.75"]]}}`))
	})

	items, err := api.BalanceSheet(context.Background(), &StockBalanceSheetParams{TSCode: "600000.SH"})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockBalanceSheetParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockBalanceSheetParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockBalanceSheetParams{
				TSCode:     "600000.SH",
				AnnDate:    "20180502",
				StartDate:  "20180101",
				EndDate:    "20180730",
				Period:     "20180331",
				ReportType: StockFinancialReportTypeSingleQuarter,
				CompType:   StockFinancialCompanyTypeInsurance,
				Fields:     []string{StockBalanceSheetFieldTotalAssets, StockBalanceSheetFieldTotalLiab},
			},
			want: `{"ts_code":"600000.SH","ann_date":"20180502","start_date":"20180101","end_date":"20180730","period":"20180331","report_type":"2","comp_type":"3"}`,
		},
		{
			name:   "no parameter",
			params: StockBalanceSheetParams{},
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
