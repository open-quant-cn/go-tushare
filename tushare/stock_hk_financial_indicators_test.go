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

func TestHKFinancialIndicators(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","end_date","ind_type","report_type","std_report_date","per_netcash_operate","per_oi","bps","basic_eps","diluted_eps","operate_income","operate_income_yoy","gross_profit","gross_profit_yoy","holder_profit","holder_profit_yoy","gross_profit_ratio","eps_ttm","operate_income_qoq","net_profit_ratio","roe_avg","gross_profit_qoq","roa","holder_profit_qoq","roe_yearly","roic_yearly","total_assets","total_liabilities","tax_ebt","ocf_sales","total_parent_equity","debt_asset_ratio","operate_profit","pretax_profit","netcash_operate","netcash_invest","netcash_finance","end_cash","divi_ratio","dividend_rate","current_ratio","common_acs","currentdebt_debt","issued_common_shares","hk_common_shares","per_shares","total_market_cap","hksk_market_cap","pe_ttm","pb_ttm","report_date_sq","report_type_sq","operate_income_sq","dps_hkd","operate_income_qoq_sq","net_profit_ratio_sq","holder_profit_sq","holder_profit_qoq_sq","roe_avg_sq","pe_ttm_sq","pb_ttm_sq","roa_sq","start_date","fiscal_year","currency","is_cny_code","dps_hkd_ly","org_type","premium_income","premium_income_yoy","net_interest_income","net_interest_income_yoy","fee_commission_income","fee_commission_income_yoy","accounts_rece_tdays","inventory_tdays","current_assets_tdays","total_assets_tdays","premium_expense","loan_deposit","loan_equity","loan_assets","deposit_equity","deposit_assets","equity_multiplier","equity_ratio"],"items":[["ts_code","name","end_date","ind_type","report_type","std_report_date",1.5,2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5,14.5,15.5,16.5,17.5,18.5,19.5,20.5,21.5,22.5,23.5,24.5,25.5,26.5,27.5,28.5,29.5,30.5,31.5,32.5,33.5,34.5,35.5,36.5,37.5,38.5,39.5,40.5,41.5,42.5,43.5,44.5,45.5,"report_date_sq","report_type_sq",46.5,47.5,48.5,49.5,50.5,51.5,52.5,53.5,54.5,55.5,"start_date","fiscal_year","currency",56.5,57.5,"org_type",58.5,59.5,60.5,61.5,62.5,63.5,64.5,65.5,66.5,67.5,68.5,69.5,70.5,71.5,72.5,73.5,74.5,75.5]]}}`))
	})

	items, err := api.HKFinancialIndicators(context.Background(), &HKFinancialIndicatorsParams{
		TSCode:     "00001.HK",
		Period:     "20241231",
		ReportType: HKFinancialIndicatorsReportTypeQ1,
		StartDate:  "20240101",
		EndDate:    "20241231",
		Fields: []string{
			HKFinancialIndicatorsFieldTSCode,
			HKFinancialIndicatorsFieldName,
			HKFinancialIndicatorsFieldEndDate,
			HKFinancialIndicatorsFieldIndType,
			HKFinancialIndicatorsFieldReportType,
			HKFinancialIndicatorsFieldStdReportDate,
			HKFinancialIndicatorsFieldPerNetcashOperate,
			HKFinancialIndicatorsFieldPerOI,
			HKFinancialIndicatorsFieldBps,
			HKFinancialIndicatorsFieldBasicEPS,
			HKFinancialIndicatorsFieldDilutedEPS,
			HKFinancialIndicatorsFieldOperateIncome,
			HKFinancialIndicatorsFieldOperateIncomeYoy,
			HKFinancialIndicatorsFieldGrossProfit,
			HKFinancialIndicatorsFieldGrossProfitYoy,
			HKFinancialIndicatorsFieldHolderProfit,
			HKFinancialIndicatorsFieldHolderProfitYoy,
			HKFinancialIndicatorsFieldGrossProfitRatio,
			HKFinancialIndicatorsFieldEPSTtm,
			HKFinancialIndicatorsFieldOperateIncomeQoq,
			HKFinancialIndicatorsFieldNetProfitRatio,
			HKFinancialIndicatorsFieldROEAvg,
			HKFinancialIndicatorsFieldGrossProfitQoq,
			HKFinancialIndicatorsFieldROA,
			HKFinancialIndicatorsFieldHolderProfitQoq,
			HKFinancialIndicatorsFieldROEYearly,
			HKFinancialIndicatorsFieldROICYearly,
			HKFinancialIndicatorsFieldTotalAssets,
			HKFinancialIndicatorsFieldTotalLiabilities,
			HKFinancialIndicatorsFieldTaxEbt,
			HKFinancialIndicatorsFieldOcfSales,
			HKFinancialIndicatorsFieldTotalParentEquity,
			HKFinancialIndicatorsFieldDebtAssetRatio,
			HKFinancialIndicatorsFieldOperateProfit,
			HKFinancialIndicatorsFieldPretaxProfit,
			HKFinancialIndicatorsFieldNetcashOperate,
			HKFinancialIndicatorsFieldNetcashInvest,
			HKFinancialIndicatorsFieldNetcashFinance,
			HKFinancialIndicatorsFieldEndCash,
			HKFinancialIndicatorsFieldDiviRatio,
			HKFinancialIndicatorsFieldDividendRate,
			HKFinancialIndicatorsFieldCurrentRatio,
			HKFinancialIndicatorsFieldCommonAcs,
			HKFinancialIndicatorsFieldCurrentdebtDebt,
			HKFinancialIndicatorsFieldIssuedCommonShares,
			HKFinancialIndicatorsFieldHkCommonShares,
			HKFinancialIndicatorsFieldPerShares,
			HKFinancialIndicatorsFieldTotalMarketCap,
			HKFinancialIndicatorsFieldHkskMarketCap,
			HKFinancialIndicatorsFieldPETtm,
			HKFinancialIndicatorsFieldPBTtm,
			HKFinancialIndicatorsFieldReportDateSq,
			HKFinancialIndicatorsFieldReportTypeSq,
			HKFinancialIndicatorsFieldOperateIncomeSq,
			HKFinancialIndicatorsFieldDpsHkd,
			HKFinancialIndicatorsFieldOperateIncomeQoqSq,
			HKFinancialIndicatorsFieldNetProfitRatioSq,
			HKFinancialIndicatorsFieldHolderProfitSq,
			HKFinancialIndicatorsFieldHolderProfitQoqSq,
			HKFinancialIndicatorsFieldROEAvgSq,
			HKFinancialIndicatorsFieldPETtmSq,
			HKFinancialIndicatorsFieldPBTtmSq,
			HKFinancialIndicatorsFieldROASq,
			HKFinancialIndicatorsFieldStartDate,
			HKFinancialIndicatorsFieldFiscalYear,
			HKFinancialIndicatorsFieldCurrency,
			HKFinancialIndicatorsFieldIsCNYCode,
			HKFinancialIndicatorsFieldDpsHkdLy,
			HKFinancialIndicatorsFieldOrgType,
			HKFinancialIndicatorsFieldPremiumIncome,
			HKFinancialIndicatorsFieldPremiumIncomeYoy,
			HKFinancialIndicatorsFieldNetInterestIncome,
			HKFinancialIndicatorsFieldNetInterestIncomeYoy,
			HKFinancialIndicatorsFieldFeeCommissionIncome,
			HKFinancialIndicatorsFieldFeeCommissionIncomeYoy,
			HKFinancialIndicatorsFieldAccountsReceTdays,
			HKFinancialIndicatorsFieldInventoryTdays,
			HKFinancialIndicatorsFieldCurrentAssetsTdays,
			HKFinancialIndicatorsFieldTotalAssetsTdays,
			HKFinancialIndicatorsFieldPremiumExpense,
			HKFinancialIndicatorsFieldLoanDeposit,
			HKFinancialIndicatorsFieldLoanEquity,
			HKFinancialIndicatorsFieldLoanAssets,
			HKFinancialIndicatorsFieldDepositEquity,
			HKFinancialIndicatorsFieldDepositAssets,
			HKFinancialIndicatorsFieldEquityMultiplier,
			HKFinancialIndicatorsFieldEquityRatio,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "hk_fina_indicator" {
		t.Fatalf("expected api_name %q, got %v", "hk_fina_indicator", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,name,end_date,ind_type,report_type,std_report_date,per_netcash_operate,per_oi,bps,basic_eps,diluted_eps,operate_income,operate_income_yoy,gross_profit,gross_profit_yoy,holder_profit,holder_profit_yoy,gross_profit_ratio,eps_ttm,operate_income_qoq,net_profit_ratio,roe_avg,gross_profit_qoq,roa,holder_profit_qoq,roe_yearly,roic_yearly,total_assets,total_liabilities,tax_ebt,ocf_sales,total_parent_equity,debt_asset_ratio,operate_profit,pretax_profit,netcash_operate,netcash_invest,netcash_finance,end_cash,divi_ratio,dividend_rate,current_ratio,common_acs,currentdebt_debt,issued_common_shares,hk_common_shares,per_shares,total_market_cap,hksk_market_cap,pe_ttm,pb_ttm,report_date_sq,report_type_sq,operate_income_sq,dps_hkd,operate_income_qoq_sq,net_profit_ratio_sq,holder_profit_sq,holder_profit_qoq_sq,roe_avg_sq,pe_ttm_sq,pb_ttm_sq,roa_sq,start_date,fiscal_year,currency,is_cny_code,dps_hkd_ly,org_type,premium_income,premium_income_yoy,net_interest_income,net_interest_income_yoy,fee_commission_income,fee_commission_income_yoy,accounts_rece_tdays,inventory_tdays,current_assets_tdays,total_assets_tdays,premium_expense,loan_deposit,loan_equity,loan_assets,deposit_equity,deposit_assets,equity_multiplier,equity_ratio" {
		t.Fatalf("expected fields %q, got %v", "ts_code,name,end_date,ind_type,report_type,std_report_date,per_netcash_operate,per_oi,bps,basic_eps,diluted_eps,operate_income,operate_income_yoy,gross_profit,gross_profit_yoy,holder_profit,holder_profit_yoy,gross_profit_ratio,eps_ttm,operate_income_qoq,net_profit_ratio,roe_avg,gross_profit_qoq,roa,holder_profit_qoq,roe_yearly,roic_yearly,total_assets,total_liabilities,tax_ebt,ocf_sales,total_parent_equity,debt_asset_ratio,operate_profit,pretax_profit,netcash_operate,netcash_invest,netcash_finance,end_cash,divi_ratio,dividend_rate,current_ratio,common_acs,currentdebt_debt,issued_common_shares,hk_common_shares,per_shares,total_market_cap,hksk_market_cap,pe_ttm,pb_ttm,report_date_sq,report_type_sq,operate_income_sq,dps_hkd,operate_income_qoq_sq,net_profit_ratio_sq,holder_profit_sq,holder_profit_qoq_sq,roe_avg_sq,pe_ttm_sq,pb_ttm_sq,roa_sq,start_date,fiscal_year,currency,is_cny_code,dps_hkd_ly,org_type,premium_income,premium_income_yoy,net_interest_income,net_interest_income_yoy,fee_commission_income,fee_commission_income_yoy,accounts_rece_tdays,inventory_tdays,current_assets_tdays,total_assets_tdays,premium_expense,loan_deposit,loan_equity,loan_assets,deposit_equity,deposit_assets,equity_multiplier,equity_ratio", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"ts_code":     "00001.HK",
		"period":      "20241231",
		"report_type": "Q1",
		"start_date":  "20240101",
		"end_date":    "20241231",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &HKFinancialIndicatorsItem{
		TSCode:                 "ts_code",
		Name:                   "name",
		EndDate:                "end_date",
		IndType:                "ind_type",
		ReportType:             "report_type",
		StdReportDate:          "std_report_date",
		PerNetcashOperate:      1.5,
		PerOI:                  2.5,
		Bps:                    3.5,
		BasicEPS:               4.5,
		DilutedEPS:             5.5,
		OperateIncome:          6.5,
		OperateIncomeYoy:       7.5,
		GrossProfit:            8.5,
		GrossProfitYoy:         9.5,
		HolderProfit:           10.5,
		HolderProfitYoy:        11.5,
		GrossProfitRatio:       12.5,
		EPSTtm:                 13.5,
		OperateIncomeQoq:       14.5,
		NetProfitRatio:         15.5,
		ROEAvg:                 16.5,
		GrossProfitQoq:         17.5,
		ROA:                    18.5,
		HolderProfitQoq:        19.5,
		ROEYearly:              20.5,
		ROICYearly:             21.5,
		TotalAssets:            22.5,
		TotalLiabilities:       23.5,
		TaxEbt:                 24.5,
		OcfSales:               25.5,
		TotalParentEquity:      26.5,
		DebtAssetRatio:         27.5,
		OperateProfit:          28.5,
		PretaxProfit:           29.5,
		NetcashOperate:         30.5,
		NetcashInvest:          31.5,
		NetcashFinance:         32.5,
		EndCash:                33.5,
		DiviRatio:              34.5,
		DividendRate:           35.5,
		CurrentRatio:           36.5,
		CommonAcs:              37.5,
		CurrentdebtDebt:        38.5,
		IssuedCommonShares:     39.5,
		HkCommonShares:         40.5,
		PerShares:              41.5,
		TotalMarketCap:         42.5,
		HkskMarketCap:          43.5,
		PETtm:                  44.5,
		PBTtm:                  45.5,
		ReportDateSq:           "report_date_sq",
		ReportTypeSq:           "report_type_sq",
		OperateIncomeSq:        46.5,
		DpsHkd:                 47.5,
		OperateIncomeQoqSq:     48.5,
		NetProfitRatioSq:       49.5,
		HolderProfitSq:         50.5,
		HolderProfitQoqSq:      51.5,
		ROEAvgSq:               52.5,
		PETtmSq:                53.5,
		PBTtmSq:                54.5,
		ROASq:                  55.5,
		StartDate:              "start_date",
		FiscalYear:             "fiscal_year",
		Currency:               "currency",
		IsCNYCode:              56.5,
		DpsHkdLy:               57.5,
		OrgType:                "org_type",
		PremiumIncome:          58.5,
		PremiumIncomeYoy:       59.5,
		NetInterestIncome:      60.5,
		NetInterestIncomeYoy:   61.5,
		FeeCommissionIncome:    62.5,
		FeeCommissionIncomeYoy: 63.5,
		AccountsReceTdays:      64.5,
		InventoryTdays:         65.5,
		CurrentAssetsTdays:     66.5,
		TotalAssetsTdays:       67.5,
		PremiumExpense:         68.5,
		LoanDeposit:            69.5,
		LoanEquity:             70.5,
		LoanAssets:             71.5,
		DepositEquity:          72.5,
		DepositAssets:          73.5,
		EquityMultiplier:       74.5,
		EquityRatio:            75.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestHKFinancialIndicatorsParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params HKFinancialIndicatorsParams
		want   string
	}{
		{
			name: "every parameter",
			params: HKFinancialIndicatorsParams{
				TSCode:     "00001.HK",
				Period:     "20241231",
				ReportType: HKFinancialIndicatorsReportTypeQ1,
				StartDate:  "20240101",
				EndDate:    "20241231",
			},
			want: `{"ts_code":"00001.HK","period":"20241231","report_type":"Q1","start_date":"20240101","end_date":"20241231"}`,
		},
		{
			name:   "no parameter",
			params: HKFinancialIndicatorsParams{},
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

func TestHKFinancialIndicatorsInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *HKFinancialIndicatorsParams
	}{
		{
			name: "missing ts_code",
			params: &HKFinancialIndicatorsParams{
				TSCode:     "",
				Period:     "20241231",
				ReportType: HKFinancialIndicatorsReportTypeQ1,
				StartDate:  "20240101",
				EndDate:    "20241231",
			},
		},
		{
			name: "period with dashes",
			params: &HKFinancialIndicatorsParams{
				TSCode:     "00001.HK",
				Period:     "2018-05-02",
				ReportType: HKFinancialIndicatorsReportTypeQ1,
				StartDate:  "20240101",
				EndDate:    "20241231",
			},
		},
		{
			name: "period out of the calendar",
			params: &HKFinancialIndicatorsParams{
				TSCode:     "00001.HK",
				Period:     "20180532",
				ReportType: HKFinancialIndicatorsReportTypeQ1,
				StartDate:  "20240101",
				EndDate:    "20241231",
			},
		},
		{
			name: "invalid report_type",
			params: &HKFinancialIndicatorsParams{
				TSCode:     "00001.HK",
				Period:     "20241231",
				ReportType: "XXXX",
				StartDate:  "20240101",
				EndDate:    "20241231",
			},
		},
		{
			name: "start_date with dashes",
			params: &HKFinancialIndicatorsParams{
				TSCode:     "00001.HK",
				Period:     "20241231",
				ReportType: HKFinancialIndicatorsReportTypeQ1,
				StartDate:  "2018-05-02",
				EndDate:    "20241231",
			},
		},
		{
			name: "start_date out of the calendar",
			params: &HKFinancialIndicatorsParams{
				TSCode:     "00001.HK",
				Period:     "20241231",
				ReportType: HKFinancialIndicatorsReportTypeQ1,
				StartDate:  "20180532",
				EndDate:    "20241231",
			},
		},
		{
			name: "end_date with dashes",
			params: &HKFinancialIndicatorsParams{
				TSCode:     "00001.HK",
				Period:     "20241231",
				ReportType: HKFinancialIndicatorsReportTypeQ1,
				StartDate:  "20240101",
				EndDate:    "2018-05-02",
			},
		},
		{
			name: "end_date out of the calendar",
			params: &HKFinancialIndicatorsParams{
				TSCode:     "00001.HK",
				Period:     "20241231",
				ReportType: HKFinancialIndicatorsReportTypeQ1,
				StartDate:  "20240101",
				EndDate:    "20180532",
			},
		},
		{
			name: "unknown field",
			params: &HKFinancialIndicatorsParams{
				TSCode:     "00001.HK",
				Period:     "20241231",
				ReportType: HKFinancialIndicatorsReportTypeQ1,
				StartDate:  "20240101",
				EndDate:    "20241231",
				Fields: []string{
					HKFinancialIndicatorsFieldTSCode,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &HKFinancialIndicatorsParams{
				TSCode:     "00001.HK",
				Period:     "20241231",
				ReportType: HKFinancialIndicatorsReportTypeQ1,
				StartDate:  "20240101",
				EndDate:    "20241231",
				Fields:     []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.HKFinancialIndicators(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestHKFinancialIndicatorsAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.HKFinancialIndicators(context.Background(), &HKFinancialIndicatorsParams{
		TSCode:     "00001.HK",
		Period:     "20241231",
		ReportType: HKFinancialIndicatorsReportTypeQ1,
		StartDate:  "20240101",
		EndDate:    "20241231",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestHKFinancialIndicatorsWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.HKFinancialIndicators(context.Background(), &HKFinancialIndicatorsParams{
		TSCode:     "00001.HK",
		Period:     "20241231",
		ReportType: HKFinancialIndicatorsReportTypeQ1,
		StartDate:  "20240101",
		EndDate:    "20241231",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestHKFinancialIndicatorsDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","end_date","ind_type","report_type","std_report_date","per_netcash_operate","per_oi","bps","basic_eps","diluted_eps","operate_income","operate_income_yoy","gross_profit","gross_profit_yoy","holder_profit","holder_profit_yoy","gross_profit_ratio","eps_ttm","operate_income_qoq","net_profit_ratio","roe_avg","gross_profit_qoq","roa","holder_profit_qoq","roe_yearly","roic_yearly","total_assets","total_liabilities","tax_ebt","ocf_sales","total_parent_equity","debt_asset_ratio","operate_profit","pretax_profit","netcash_operate","netcash_invest","netcash_finance","end_cash","divi_ratio","dividend_rate","current_ratio","common_acs","currentdebt_debt","issued_common_shares","hk_common_shares","per_shares","total_market_cap","hksk_market_cap","pe_ttm","pb_ttm","report_date_sq","report_type_sq","operate_income_sq","dps_hkd","operate_income_qoq_sq","net_profit_ratio_sq","holder_profit_sq","holder_profit_qoq_sq","roe_avg_sq","pe_ttm_sq","pb_ttm_sq","roa_sq","start_date","fiscal_year","currency","is_cny_code","dps_hkd_ly","org_type","premium_income","premium_income_yoy","net_interest_income","net_interest_income_yoy","fee_commission_income","fee_commission_income_yoy","accounts_rece_tdays","inventory_tdays","current_assets_tdays","total_assets_tdays","premium_expense","loan_deposit","loan_equity","loan_assets","deposit_equity","deposit_assets","equity_multiplier","equity_ratio"],"items":[["ts_code","name","end_date","ind_type","report_type","std_report_date","0.5",2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5,14.5,15.5,16.5,17.5,18.5,19.5,20.5,21.5,22.5,23.5,24.5,25.5,26.5,27.5,28.5,29.5,30.5,31.5,32.5,33.5,34.5,35.5,36.5,37.5,38.5,39.5,40.5,41.5,42.5,43.5,44.5,45.5,"report_date_sq","report_type_sq",46.5,47.5,48.5,49.5,50.5,51.5,52.5,53.5,54.5,55.5,"start_date","fiscal_year","currency",56.5,57.5,"org_type",58.5,59.5,60.5,61.5,62.5,63.5,64.5,65.5,66.5,67.5,68.5,69.5,70.5,71.5,72.5,73.5,74.5,75.5]]}}`))
	})

	items, err := api.HKFinancialIndicators(context.Background(), &HKFinancialIndicatorsParams{
		TSCode:     "00001.HK",
		Period:     "20241231",
		ReportType: HKFinancialIndicatorsReportTypeQ1,
		StartDate:  "20240101",
		EndDate:    "20241231",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestHKFinancialIndicatorsDoesNotPaginate(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["ts_code"]],"has_more":true}}`))
	})

	if _, err := api.HKFinancialIndicators(context.Background(), &HKFinancialIndicatorsParams{
		TSCode:     "00001.HK",
		Period:     "20241231",
		ReportType: HKFinancialIndicatorsReportTypeQ1,
		StartDate:  "20240101",
		EndDate:    "20241231",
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

func TestHKFinancialIndicatorsInvalidRequestOption(t *testing.T) {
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

	params := &HKFinancialIndicatorsParams{
		TSCode:     "00001.HK",
		Period:     "20241231",
		ReportType: HKFinancialIndicatorsReportTypeQ1,
		StartDate:  "20240101",
		EndDate:    "20241231",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.HKFinancialIndicators(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestHKFinancialIndicatorsNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.HKFinancialIndicators(context.Background(), nil); err == nil {
		t.Fatal("expected an error")
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}
