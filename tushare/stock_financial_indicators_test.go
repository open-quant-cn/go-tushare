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

func TestStockFinancialIndicators(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","end_date","eps","dt_eps"],"items":[["600000.SH","20180502","20180331",0.5,0.45],["600000.SH","20180830","20180630",0.6,0.55]]}}`))
	})

	items, err := api.FinancialIndicators(context.Background(), &StockFinancialIndicatorsParams{
		TSCode: "600000.SH",
		Fields: []string{
			StockFinancialIndicatorsFieldTSCode,
			StockFinancialIndicatorsFieldAnnDate,
			StockFinancialIndicatorsFieldEndDate,
			StockFinancialIndicatorsFieldEPS,
			StockFinancialIndicatorsFieldDtEPS,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fina_indicator" {
		t.Fatalf("expected api_name %q, got %v", "fina_indicator", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,ann_date,end_date,eps,dt_eps" {
		t.Fatalf("expected fields %q, got %v", "ts_code,ann_date,end_date,eps,dt_eps", got)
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
	if first.EPS != 0.5 {
		t.Errorf("expected eps %v, got %v", 0.5, first.EPS)
	}
	if first.DtEPS != 0.45 {
		t.Errorf("expected dt_eps %v, got %v", 0.45, first.DtEPS)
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
	if second.EPS != 0.6 {
		t.Errorf("expected eps %v, got %v", 0.6, second.EPS)
	}
	if second.DtEPS != 0.55 {
		t.Errorf("expected dt_eps %v, got %v", 0.55, second.DtEPS)
	}
}

func TestStockFinancialIndicatorsAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","end_date","eps","dt_eps","total_revenue_ps","revenue_ps","capital_rese_ps","surplus_rese_ps","undist_profit_ps","extra_item","profit_dedt","gross_margin","current_ratio","quick_ratio","cash_ratio","invturn_days","arturn_days","inv_turn","ar_turn","ca_turn","fa_turn","assets_turn","op_income","valuechange_income","interst_income","daa","ebit","ebitda","fcff","fcfe","current_exint","noncurrent_exint","interestdebt","netdebt","tangible_asset","working_capital","networking_capital","invest_capital","retained_earnings","diluted2_eps","bps","ocfps","retainedps","cfps","ebit_ps","fcff_ps","fcfe_ps","netprofit_margin","grossprofit_margin","cogs_of_sales","expense_of_sales","profit_to_gr","saleexp_to_gr","adminexp_of_gr","finaexp_of_gr","impai_ttm","gc_of_gr","op_of_gr","ebit_of_gr","roe","roe_waa","roe_dt","roa","npta","roic","roe_yearly","roa2_yearly","roe_avg","opincome_of_ebt","investincome_of_ebt","n_op_profit_of_ebt","tax_to_ebt","dtprofit_to_profit","salescash_to_or","ocf_to_or","ocf_to_opincome","capitalized_to_da","debt_to_assets","assets_to_eqt","dp_assets_to_eqt","ca_to_assets","nca_to_assets","tbassets_to_totalassets","int_to_talcap","eqt_to_talcapital","currentdebt_to_debt","longdeb_to_debt","ocf_to_shortdebt","debt_to_eqt","eqt_to_debt","eqt_to_interestdebt","tangibleasset_to_debt","tangasset_to_intdebt","tangibleasset_to_netdebt","ocf_to_debt","ocf_to_interestdebt","ocf_to_netdebt","ebit_to_interest","longdebt_to_workingcapital","ebitda_to_debt","turn_days","roa_yearly","roa_dp","fixed_assets","profit_prefin_exp","non_op_profit","op_to_ebt","nop_to_ebt","ocf_to_profit","cash_to_liqdebt","cash_to_liqdebt_withinterest","op_to_liqdebt","op_to_debt","roic_yearly","total_fa_trun","profit_to_op","q_opincome","q_investincome","q_dtprofit","q_eps","q_netprofit_margin","q_gsprofit_margin","q_exp_to_sales","q_profit_to_gr","q_saleexp_to_gr","q_adminexp_to_gr","q_finaexp_to_gr","q_impair_to_gr_ttm","q_gc_to_gr","q_op_to_gr","q_roe","q_dt_roe","q_npta","q_opincome_to_ebt","q_investincome_to_ebt","q_dtprofit_to_profit","q_salescash_to_or","q_ocf_to_sales","q_ocf_to_or","basic_eps_yoy","dt_eps_yoy","cfps_yoy","op_yoy","ebt_yoy","netprofit_yoy","dt_netprofit_yoy","ocf_yoy","roe_yoy","bps_yoy","assets_yoy","eqt_yoy","tr_yoy","or_yoy","q_gr_yoy","q_gr_qoq","q_sales_yoy","q_sales_qoq","q_op_yoy","q_op_qoq","q_profit_yoy","q_profit_qoq","q_netprofit_yoy","q_netprofit_qoq","equity_yoy","rd_exp","update_flag"],"items":[["ts_code","ann_date","end_date",4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5,14.5,15.5,16.5,17.5,18.5,19.5,20.5,21.5,22.5,23.5,24.5,25.5,26.5,27.5,28.5,29.5,30.5,31.5,32.5,33.5,34.5,35.5,36.5,37.5,38.5,39.5,40.5,41.5,42.5,43.5,44.5,45.5,46.5,47.5,48.5,49.5,50.5,51.5,52.5,53.5,54.5,55.5,56.5,57.5,58.5,59.5,60.5,61.5,62.5,63.5,64.5,65.5,66.5,67.5,68.5,69.5,70.5,71.5,72.5,73.5,74.5,75.5,76.5,77.5,78.5,79.5,80.5,81.5,82.5,83.5,84.5,85.5,86.5,87.5,88.5,89.5,90.5,91.5,92.5,93.5,94.5,95.5,96.5,97.5,98.5,99.5,100.5,101.5,102.5,103.5,104.5,105.5,106.5,107.5,108.5,109.5,110.5,111.5,112.5,113.5,114.5,115.5,116.5,117.5,118.5,119.5,120.5,121.5,122.5,123.5,124.5,125.5,126.5,127.5,128.5,129.5,130.5,131.5,132.5,133.5,134.5,135.5,136.5,137.5,138.5,139.5,140.5,141.5,142.5,143.5,144.5,145.5,146.5,147.5,148.5,149.5,150.5,151.5,152.5,153.5,154.5,155.5,156.5,157.5,158.5,159.5,160.5,161.5,162.5,163.5,164.5,165.5,166.5,"update_flag"]]}}`))
	})

	items, err := api.FinancialIndicators(context.Background(), &StockFinancialIndicatorsParams{
		TSCode: "600000.SH",
		Fields: StockFinancialIndicatorsFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,ann_date,end_date,eps,dt_eps,total_revenue_ps,revenue_ps,capital_rese_ps,surplus_rese_ps,undist_profit_ps,extra_item,profit_dedt,gross_margin,current_ratio,quick_ratio,cash_ratio,invturn_days,arturn_days,inv_turn,ar_turn,ca_turn,fa_turn,assets_turn,op_income,valuechange_income,interst_income,daa,ebit,ebitda,fcff,fcfe,current_exint,noncurrent_exint,interestdebt,netdebt,tangible_asset,working_capital,networking_capital,invest_capital,retained_earnings,diluted2_eps,bps,ocfps,retainedps,cfps,ebit_ps,fcff_ps,fcfe_ps,netprofit_margin,grossprofit_margin,cogs_of_sales,expense_of_sales,profit_to_gr,saleexp_to_gr,adminexp_of_gr,finaexp_of_gr,impai_ttm,gc_of_gr,op_of_gr,ebit_of_gr,roe,roe_waa,roe_dt,roa,npta,roic,roe_yearly,roa2_yearly,roe_avg,opincome_of_ebt,investincome_of_ebt,n_op_profit_of_ebt,tax_to_ebt,dtprofit_to_profit,salescash_to_or,ocf_to_or,ocf_to_opincome,capitalized_to_da,debt_to_assets,assets_to_eqt,dp_assets_to_eqt,ca_to_assets,nca_to_assets,tbassets_to_totalassets,int_to_talcap,eqt_to_talcapital,currentdebt_to_debt,longdeb_to_debt,ocf_to_shortdebt,debt_to_eqt,eqt_to_debt,eqt_to_interestdebt,tangibleasset_to_debt,tangasset_to_intdebt,tangibleasset_to_netdebt,ocf_to_debt,ocf_to_interestdebt,ocf_to_netdebt,ebit_to_interest,longdebt_to_workingcapital,ebitda_to_debt,turn_days,roa_yearly,roa_dp,fixed_assets,profit_prefin_exp,non_op_profit,op_to_ebt,nop_to_ebt,ocf_to_profit,cash_to_liqdebt,cash_to_liqdebt_withinterest,op_to_liqdebt,op_to_debt,roic_yearly,total_fa_trun,profit_to_op,q_opincome,q_investincome,q_dtprofit,q_eps,q_netprofit_margin,q_gsprofit_margin,q_exp_to_sales,q_profit_to_gr,q_saleexp_to_gr,q_adminexp_to_gr,q_finaexp_to_gr,q_impair_to_gr_ttm,q_gc_to_gr,q_op_to_gr,q_roe,q_dt_roe,q_npta,q_opincome_to_ebt,q_investincome_to_ebt,q_dtprofit_to_profit,q_salescash_to_or,q_ocf_to_sales,q_ocf_to_or,basic_eps_yoy,dt_eps_yoy,cfps_yoy,op_yoy,ebt_yoy,netprofit_yoy,dt_netprofit_yoy,ocf_yoy,roe_yoy,bps_yoy,assets_yoy,eqt_yoy,tr_yoy,or_yoy,q_gr_yoy,q_gr_qoq,q_sales_yoy,q_sales_qoq,q_op_yoy,q_op_qoq,q_profit_yoy,q_profit_qoq,q_netprofit_yoy,q_netprofit_qoq,equity_yoy,rd_exp,update_flag"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockFinancialIndicatorsItem{
		TSCode:                    "ts_code",
		AnnDate:                   "ann_date",
		EndDate:                   "end_date",
		EPS:                       4.5,
		DtEPS:                     5.5,
		TotalRevenuePS:            6.5,
		RevenuePS:                 7.5,
		CapitalResePS:             8.5,
		SurplusResePS:             9.5,
		UndistProfitPS:            10.5,
		ExtraItem:                 11.5,
		ProfitDedt:                12.5,
		GrossMargin:               13.5,
		CurrentRatio:              14.5,
		QuickRatio:                15.5,
		CashRatio:                 16.5,
		InvturnDays:               17.5,
		ArturnDays:                18.5,
		InvTurn:                   19.5,
		ArTurn:                    20.5,
		CaTurn:                    21.5,
		FaTurn:                    22.5,
		AssetsTurn:                23.5,
		OpIncome:                  24.5,
		ValuechangeIncome:         25.5,
		InterstIncome:             26.5,
		Daa:                       27.5,
		EBIT:                      28.5,
		EBITDA:                    29.5,
		FCFF:                      30.5,
		FCFE:                      31.5,
		CurrentExint:              32.5,
		NoncurrentExint:           33.5,
		Interestdebt:              34.5,
		Netdebt:                   35.5,
		TangibleAsset:             36.5,
		WorkingCapital:            37.5,
		NetworkingCapital:         38.5,
		InvestCapital:             39.5,
		RetainedEarnings:          40.5,
		Diluted2EPS:               41.5,
		BPS:                       42.5,
		OCFPS:                     43.5,
		Retainedps:                44.5,
		CFPS:                      45.5,
		EBITPS:                    46.5,
		FCFFPS:                    47.5,
		FCFEPS:                    48.5,
		NetprofitMargin:           49.5,
		GrossprofitMargin:         50.5,
		CogsOfSales:               51.5,
		ExpenseOfSales:            52.5,
		ProfitToGr:                53.5,
		SaleexpToGr:               54.5,
		AdminexpOfGr:              55.5,
		FinaexpOfGr:               56.5,
		ImpaiTtm:                  57.5,
		GcOfGr:                    58.5,
		OpOfGr:                    59.5,
		EBITOfGr:                  60.5,
		ROE:                       61.5,
		ROEWaa:                    62.5,
		ROEDt:                     63.5,
		ROA:                       64.5,
		Npta:                      65.5,
		ROIC:                      66.5,
		ROEYearly:                 67.5,
		Roa2Yearly:                68.5,
		ROEAvg:                    69.5,
		OpincomeOfEbt:             70.5,
		InvestincomeOfEbt:         71.5,
		NOpProfitOfEbt:            72.5,
		TaxToEbt:                  73.5,
		DtprofitToProfit:          74.5,
		SalescashToOr:             75.5,
		OcfToOr:                   76.5,
		OcfToOpincome:             77.5,
		CapitalizedToDa:           78.5,
		DebtToAssets:              79.5,
		AssetsToEqt:               80.5,
		DpAssetsToEqt:             81.5,
		CaToAssets:                82.5,
		NcaToAssets:               83.5,
		TbassetsToTotalassets:     84.5,
		IntToTalcap:               85.5,
		EqtToTalcapital:           86.5,
		CurrentdebtToDebt:         87.5,
		LongdebToDebt:             88.5,
		OcfToShortdebt:            89.5,
		DebtToEqt:                 90.5,
		EqtToDebt:                 91.5,
		EqtToInterestdebt:         92.5,
		TangibleassetToDebt:       93.5,
		TangassetToIntdebt:        94.5,
		TangibleassetToNetdebt:    95.5,
		OcfToDebt:                 96.5,
		OcfToInterestdebt:         97.5,
		OcfToNetdebt:              98.5,
		EBITToInterest:            99.5,
		LongdebtToWorkingcapital:  100.5,
		EBITDAToDebt:              101.5,
		TurnDays:                  102.5,
		ROAYearly:                 103.5,
		ROADp:                     104.5,
		FixedAssets:               105.5,
		ProfitPrefinExp:           106.5,
		NonOpProfit:               107.5,
		OpToEbt:                   108.5,
		NopToEbt:                  109.5,
		OcfToProfit:               110.5,
		CashToLiqdebt:             111.5,
		CashToLiqdebtWithinterest: 112.5,
		OpToLiqdebt:               113.5,
		OpToDebt:                  114.5,
		ROICYearly:                115.5,
		TotalFaTrun:               116.5,
		ProfitToOp:                117.5,
		QOpincome:                 118.5,
		QInvestincome:             119.5,
		QDtprofit:                 120.5,
		QEPS:                      121.5,
		QNetprofitMargin:          122.5,
		QGsprofitMargin:           123.5,
		QExpToSales:               124.5,
		QProfitToGr:               125.5,
		QSaleexpToGr:              126.5,
		QAdminexpToGr:             127.5,
		QFinaexpToGr:              128.5,
		QImpairToGrTtm:            129.5,
		QGcToGr:                   130.5,
		QOpToGr:                   131.5,
		QROE:                      132.5,
		QDtROE:                    133.5,
		QNpta:                     134.5,
		QOpincomeToEbt:            135.5,
		QInvestincomeToEbt:        136.5,
		QDtprofitToProfit:         137.5,
		QSalescashToOr:            138.5,
		QOcfToSales:               139.5,
		QOcfToOr:                  140.5,
		BasicEPSYoy:               141.5,
		DtEPSYoy:                  142.5,
		CFPSYoy:                   143.5,
		OpYoy:                     144.5,
		EbtYoy:                    145.5,
		NetprofitYoy:              146.5,
		DtNetprofitYoy:            147.5,
		OcfYoy:                    148.5,
		ROEYoy:                    149.5,
		BPSYoy:                    150.5,
		AssetsYoy:                 151.5,
		EqtYoy:                    152.5,
		TrYoy:                     153.5,
		OrYoy:                     154.5,
		QGrYoy:                    155.5,
		QGrQoq:                    156.5,
		QSalesYoy:                 157.5,
		QSalesQoq:                 158.5,
		QOpYoy:                    159.5,
		QOpQoq:                    160.5,
		QProfitYoy:                161.5,
		QProfitQoq:                162.5,
		QNetprofitYoy:             163.5,
		QNetprofitQoq:             164.5,
		EquityYoy:                 165.5,
		RdExp:                     166.5,
		UpdateFlag:                "update_flag",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockFinancialIndicatorsAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.FinancialIndicators(context.Background(), &StockFinancialIndicatorsParams{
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

func TestStockFinancialIndicatorsWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FinancialIndicators(context.Background(), &StockFinancialIndicatorsParams{
		TSCode: "600000.SH",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockFinancialIndicatorsAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.FinancialIndicators(context.Background(), &StockFinancialIndicatorsParams{
		TSCode:    "600000.SH",
		AnnDate:   "20180502",
		StartDate: "20170101",
		EndDate:   "20180730",
		Period:    "20180331",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "600000.SH",
		"ann_date":   "20180502",
		"start_date": "20170101",
		"end_date":   "20180730",
		"period":     "20180331",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockFinancialIndicatorsInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockFinancialIndicatorsParams
	}{
		{"no parameter", nil},
		{"missing ts_code", &StockFinancialIndicatorsParams{}},
		{"ts_code without suffix", &StockFinancialIndicatorsParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockFinancialIndicatorsParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockFinancialIndicatorsParams{TSCode: "600000.SH, 600036.SH"}},
		{"ann_date with dashes", &StockFinancialIndicatorsParams{TSCode: "600000.SH", AnnDate: "2018-05-02"}},
		{"ann_date out of the calendar", &StockFinancialIndicatorsParams{TSCode: "600000.SH", AnnDate: "20180532"}},
		{"start_date with dashes", &StockFinancialIndicatorsParams{TSCode: "600000.SH", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockFinancialIndicatorsParams{TSCode: "600000.SH", StartDate: "20180532"}},
		{"end_date with dashes", &StockFinancialIndicatorsParams{TSCode: "600000.SH", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockFinancialIndicatorsParams{TSCode: "600000.SH", EndDate: "20180532"}},
		{"period with dashes", &StockFinancialIndicatorsParams{TSCode: "600000.SH", Period: "2018-05-02"}},
		{"period out of the calendar", &StockFinancialIndicatorsParams{TSCode: "600000.SH", Period: "20180532"}},
		{"unknown field", &StockFinancialIndicatorsParams{TSCode: "600000.SH", Fields: []string{StockFinancialIndicatorsFieldTSCode, "unknown_field"}}},
		{"empty field", &StockFinancialIndicatorsParams{TSCode: "600000.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FinancialIndicators(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockFinancialIndicatorsInvalidRequestOption(t *testing.T) {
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

	params := &StockFinancialIndicatorsParams{
		TSCode: "600000.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FinancialIndicators(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockFinancialIndicatorsDoesNotPaginate(t *testing.T) {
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

	if _, err := api.FinancialIndicators(context.Background(), &StockFinancialIndicatorsParams{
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

func TestStockFinancialIndicatorsDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","eps"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.FinancialIndicators(context.Background(), &StockFinancialIndicatorsParams{
		TSCode: "600000.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockFinancialIndicatorsParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockFinancialIndicatorsParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockFinancialIndicatorsParams{
				TSCode:    "600000.SH",
				AnnDate:   "20180502",
				StartDate: "20170101",
				EndDate:   "20180730",
				Period:    "20180331",
			},
			want: `{"ts_code":"600000.SH","ann_date":"20180502","start_date":"20170101","end_date":"20180730","period":"20180331"}`,
		},
		{
			name:   "no parameter",
			params: StockFinancialIndicatorsParams{},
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
