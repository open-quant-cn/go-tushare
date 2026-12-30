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

func TestUSFinancialIndicators(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","end_date","ind_type","security_name_abbr","accounting_standards","notice_date","start_date","std_report_date","financial_date","currency","date_type","report_type","operate_income","operate_income_yoy","gross_profit","gross_profit_yoy","parent_holder_netprofit","parent_holder_netprofit_yoy","basic_eps","diluted_eps","gross_profit_ratio","net_profit_ratio","accounts_rece_tr","inventory_tr","total_assets_tr","accounts_rece_tdays","inventory_tdays","total_assets_tdays","roe_avg","roa","current_ratio","speed_ratio","ocf_liqdebt","debt_asset_ratio","equity_ratio","basic_eps_yoy","gross_profit_ratio_yoy","net_profit_ratio_yoy","roe_avg_yoy","roa_yoy","debt_asset_ratio_yoy","current_ratio_yoy","speed_ratio_yoy","currency_abbr","total_income","total_income_yoy","premium_income","premium_income_yoy","basic_eps_cs","basic_eps_cs_yoy","diluted_eps_cs","payout_ratio","capitial_ratio","roe","roe_yoy","debt_ratio","debt_ratio_yoy","net_interest_income","net_interest_income_yoy","diluted_eps_cs_yoy","loan_loss_provision","loan_loss_provision_yoy","loan_deposit","loan_equity","loan_assets","deposit_equity","deposit_assets","rol","rod"],"items":[["ts_code","end_date","ind_type","security_name_abbr","accounting_standards","notice_date","start_date","std_report_date","financial_date","currency","date_type","report_type",1.5,2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5,14.5,15.5,16.5,17.5,18.5,19.5,20.5,21.5,22.5,23.5,24.5,25.5,26.5,27.5,28.5,29.5,30.5,31.5,"currency_abbr",32.5,33.5,34.5,35.5,36.5,37.5,38.5,39.5,40.5,41.5,42.5,43.5,44.5,45.5,46.5,47.5,48.5,49.5,50.5,51.5,52.5,53.5,54.5,55.5,56.5]]}}`))
	})

	items, err := api.USFinancialIndicators(context.Background(), &USFinancialIndicatorsParams{
		TSCode:     "AAPL",
		Period:     "20241231",
		ReportType: USFinancialIndicatorsReportTypeQ1,
		StartDate:  "20240101",
		EndDate:    "20241231",
		Fields: []string{
			USFinancialIndicatorsFieldTSCode,
			USFinancialIndicatorsFieldEndDate,
			USFinancialIndicatorsFieldIndType,
			USFinancialIndicatorsFieldSecurityNameAbbr,
			USFinancialIndicatorsFieldAccountingStandards,
			USFinancialIndicatorsFieldNoticeDate,
			USFinancialIndicatorsFieldStartDate,
			USFinancialIndicatorsFieldStdReportDate,
			USFinancialIndicatorsFieldFinancialDate,
			USFinancialIndicatorsFieldCurrency,
			USFinancialIndicatorsFieldDateType,
			USFinancialIndicatorsFieldReportType,
			USFinancialIndicatorsFieldOperateIncome,
			USFinancialIndicatorsFieldOperateIncomeYoy,
			USFinancialIndicatorsFieldGrossProfit,
			USFinancialIndicatorsFieldGrossProfitYoy,
			USFinancialIndicatorsFieldParentHolderNetprofit,
			USFinancialIndicatorsFieldParentHolderNetprofitYoy,
			USFinancialIndicatorsFieldBasicEPS,
			USFinancialIndicatorsFieldDilutedEPS,
			USFinancialIndicatorsFieldGrossProfitRatio,
			USFinancialIndicatorsFieldNetProfitRatio,
			USFinancialIndicatorsFieldAccountsReceTr,
			USFinancialIndicatorsFieldInventoryTr,
			USFinancialIndicatorsFieldTotalAssetsTr,
			USFinancialIndicatorsFieldAccountsReceTdays,
			USFinancialIndicatorsFieldInventoryTdays,
			USFinancialIndicatorsFieldTotalAssetsTdays,
			USFinancialIndicatorsFieldROEAvg,
			USFinancialIndicatorsFieldROA,
			USFinancialIndicatorsFieldCurrentRatio,
			USFinancialIndicatorsFieldSpeedRatio,
			USFinancialIndicatorsFieldOcfLiqdebt,
			USFinancialIndicatorsFieldDebtAssetRatio,
			USFinancialIndicatorsFieldEquityRatio,
			USFinancialIndicatorsFieldBasicEPSYoy,
			USFinancialIndicatorsFieldGrossProfitRatioYoy,
			USFinancialIndicatorsFieldNetProfitRatioYoy,
			USFinancialIndicatorsFieldROEAvgYoy,
			USFinancialIndicatorsFieldROAYoy,
			USFinancialIndicatorsFieldDebtAssetRatioYoy,
			USFinancialIndicatorsFieldCurrentRatioYoy,
			USFinancialIndicatorsFieldSpeedRatioYoy,
			USFinancialIndicatorsFieldCurrencyAbbr,
			USFinancialIndicatorsFieldTotalIncome,
			USFinancialIndicatorsFieldTotalIncomeYoy,
			USFinancialIndicatorsFieldPremiumIncome,
			USFinancialIndicatorsFieldPremiumIncomeYoy,
			USFinancialIndicatorsFieldBasicEPSCs,
			USFinancialIndicatorsFieldBasicEPSCsYoy,
			USFinancialIndicatorsFieldDilutedEPSCs,
			USFinancialIndicatorsFieldPayoutRatio,
			USFinancialIndicatorsFieldCapitialRatio,
			USFinancialIndicatorsFieldROE,
			USFinancialIndicatorsFieldROEYoy,
			USFinancialIndicatorsFieldDebtRatio,
			USFinancialIndicatorsFieldDebtRatioYoy,
			USFinancialIndicatorsFieldNetInterestIncome,
			USFinancialIndicatorsFieldNetInterestIncomeYoy,
			USFinancialIndicatorsFieldDilutedEPSCsYoy,
			USFinancialIndicatorsFieldLoanLossProvision,
			USFinancialIndicatorsFieldLoanLossProvisionYoy,
			USFinancialIndicatorsFieldLoanDeposit,
			USFinancialIndicatorsFieldLoanEquity,
			USFinancialIndicatorsFieldLoanAssets,
			USFinancialIndicatorsFieldDepositEquity,
			USFinancialIndicatorsFieldDepositAssets,
			USFinancialIndicatorsFieldRol,
			USFinancialIndicatorsFieldRod,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "us_fina_indicator" {
		t.Fatalf("expected api_name %q, got %v", "us_fina_indicator", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,end_date,ind_type,security_name_abbr,accounting_standards,notice_date,start_date,std_report_date,financial_date,currency,date_type,report_type,operate_income,operate_income_yoy,gross_profit,gross_profit_yoy,parent_holder_netprofit,parent_holder_netprofit_yoy,basic_eps,diluted_eps,gross_profit_ratio,net_profit_ratio,accounts_rece_tr,inventory_tr,total_assets_tr,accounts_rece_tdays,inventory_tdays,total_assets_tdays,roe_avg,roa,current_ratio,speed_ratio,ocf_liqdebt,debt_asset_ratio,equity_ratio,basic_eps_yoy,gross_profit_ratio_yoy,net_profit_ratio_yoy,roe_avg_yoy,roa_yoy,debt_asset_ratio_yoy,current_ratio_yoy,speed_ratio_yoy,currency_abbr,total_income,total_income_yoy,premium_income,premium_income_yoy,basic_eps_cs,basic_eps_cs_yoy,diluted_eps_cs,payout_ratio,capitial_ratio,roe,roe_yoy,debt_ratio,debt_ratio_yoy,net_interest_income,net_interest_income_yoy,diluted_eps_cs_yoy,loan_loss_provision,loan_loss_provision_yoy,loan_deposit,loan_equity,loan_assets,deposit_equity,deposit_assets,rol,rod" {
		t.Fatalf("expected fields %q, got %v", "ts_code,end_date,ind_type,security_name_abbr,accounting_standards,notice_date,start_date,std_report_date,financial_date,currency,date_type,report_type,operate_income,operate_income_yoy,gross_profit,gross_profit_yoy,parent_holder_netprofit,parent_holder_netprofit_yoy,basic_eps,diluted_eps,gross_profit_ratio,net_profit_ratio,accounts_rece_tr,inventory_tr,total_assets_tr,accounts_rece_tdays,inventory_tdays,total_assets_tdays,roe_avg,roa,current_ratio,speed_ratio,ocf_liqdebt,debt_asset_ratio,equity_ratio,basic_eps_yoy,gross_profit_ratio_yoy,net_profit_ratio_yoy,roe_avg_yoy,roa_yoy,debt_asset_ratio_yoy,current_ratio_yoy,speed_ratio_yoy,currency_abbr,total_income,total_income_yoy,premium_income,premium_income_yoy,basic_eps_cs,basic_eps_cs_yoy,diluted_eps_cs,payout_ratio,capitial_ratio,roe,roe_yoy,debt_ratio,debt_ratio_yoy,net_interest_income,net_interest_income_yoy,diluted_eps_cs_yoy,loan_loss_provision,loan_loss_provision_yoy,loan_deposit,loan_equity,loan_assets,deposit_equity,deposit_assets,rol,rod", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"ts_code":     "AAPL",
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

	want := &USFinancialIndicatorsItem{
		TSCode:                   "ts_code",
		EndDate:                  "end_date",
		IndType:                  "ind_type",
		SecurityNameAbbr:         "security_name_abbr",
		AccountingStandards:      "accounting_standards",
		NoticeDate:               "notice_date",
		StartDate:                "start_date",
		StdReportDate:            "std_report_date",
		FinancialDate:            "financial_date",
		Currency:                 "currency",
		DateType:                 "date_type",
		ReportType:               "report_type",
		OperateIncome:            1.5,
		OperateIncomeYoy:         2.5,
		GrossProfit:              3.5,
		GrossProfitYoy:           4.5,
		ParentHolderNetprofit:    5.5,
		ParentHolderNetprofitYoy: 6.5,
		BasicEPS:                 7.5,
		DilutedEPS:               8.5,
		GrossProfitRatio:         9.5,
		NetProfitRatio:           10.5,
		AccountsReceTr:           11.5,
		InventoryTr:              12.5,
		TotalAssetsTr:            13.5,
		AccountsReceTdays:        14.5,
		InventoryTdays:           15.5,
		TotalAssetsTdays:         16.5,
		ROEAvg:                   17.5,
		ROA:                      18.5,
		CurrentRatio:             19.5,
		SpeedRatio:               20.5,
		OcfLiqdebt:               21.5,
		DebtAssetRatio:           22.5,
		EquityRatio:              23.5,
		BasicEPSYoy:              24.5,
		GrossProfitRatioYoy:      25.5,
		NetProfitRatioYoy:        26.5,
		ROEAvgYoy:                27.5,
		ROAYoy:                   28.5,
		DebtAssetRatioYoy:        29.5,
		CurrentRatioYoy:          30.5,
		SpeedRatioYoy:            31.5,
		CurrencyAbbr:             "currency_abbr",
		TotalIncome:              32.5,
		TotalIncomeYoy:           33.5,
		PremiumIncome:            34.5,
		PremiumIncomeYoy:         35.5,
		BasicEPSCs:               36.5,
		BasicEPSCsYoy:            37.5,
		DilutedEPSCs:             38.5,
		PayoutRatio:              39.5,
		CapitialRatio:            40.5,
		ROE:                      41.5,
		ROEYoy:                   42.5,
		DebtRatio:                43.5,
		DebtRatioYoy:             44.5,
		NetInterestIncome:        45.5,
		NetInterestIncomeYoy:     46.5,
		DilutedEPSCsYoy:          47.5,
		LoanLossProvision:        48.5,
		LoanLossProvisionYoy:     49.5,
		LoanDeposit:              50.5,
		LoanEquity:               51.5,
		LoanAssets:               52.5,
		DepositEquity:            53.5,
		DepositAssets:            54.5,
		Rol:                      55.5,
		Rod:                      56.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestUSFinancialIndicatorsParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params USFinancialIndicatorsParams
		want   string
	}{
		{
			name: "every parameter",
			params: USFinancialIndicatorsParams{
				TSCode:     "AAPL",
				Period:     "20241231",
				ReportType: USFinancialIndicatorsReportTypeQ1,
				StartDate:  "20240101",
				EndDate:    "20241231",
			},
			want: `{"ts_code":"AAPL","period":"20241231","report_type":"Q1","start_date":"20240101","end_date":"20241231"}`,
		},
		{
			name:   "no parameter",
			params: USFinancialIndicatorsParams{},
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

func TestUSFinancialIndicatorsInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *USFinancialIndicatorsParams
	}{
		{
			name: "missing ts_code",
			params: &USFinancialIndicatorsParams{
				TSCode:     "",
				Period:     "20241231",
				ReportType: USFinancialIndicatorsReportTypeQ1,
				StartDate:  "20240101",
				EndDate:    "20241231",
			},
		},
		{
			name: "period with dashes",
			params: &USFinancialIndicatorsParams{
				TSCode:     "AAPL",
				Period:     "2018-05-02",
				ReportType: USFinancialIndicatorsReportTypeQ1,
				StartDate:  "20240101",
				EndDate:    "20241231",
			},
		},
		{
			name: "period out of the calendar",
			params: &USFinancialIndicatorsParams{
				TSCode:     "AAPL",
				Period:     "20180532",
				ReportType: USFinancialIndicatorsReportTypeQ1,
				StartDate:  "20240101",
				EndDate:    "20241231",
			},
		},
		{
			name: "invalid report_type",
			params: &USFinancialIndicatorsParams{
				TSCode:     "AAPL",
				Period:     "20241231",
				ReportType: "XXXX",
				StartDate:  "20240101",
				EndDate:    "20241231",
			},
		},
		{
			name: "start_date with dashes",
			params: &USFinancialIndicatorsParams{
				TSCode:     "AAPL",
				Period:     "20241231",
				ReportType: USFinancialIndicatorsReportTypeQ1,
				StartDate:  "2018-05-02",
				EndDate:    "20241231",
			},
		},
		{
			name: "start_date out of the calendar",
			params: &USFinancialIndicatorsParams{
				TSCode:     "AAPL",
				Period:     "20241231",
				ReportType: USFinancialIndicatorsReportTypeQ1,
				StartDate:  "20180532",
				EndDate:    "20241231",
			},
		},
		{
			name: "end_date with dashes",
			params: &USFinancialIndicatorsParams{
				TSCode:     "AAPL",
				Period:     "20241231",
				ReportType: USFinancialIndicatorsReportTypeQ1,
				StartDate:  "20240101",
				EndDate:    "2018-05-02",
			},
		},
		{
			name: "end_date out of the calendar",
			params: &USFinancialIndicatorsParams{
				TSCode:     "AAPL",
				Period:     "20241231",
				ReportType: USFinancialIndicatorsReportTypeQ1,
				StartDate:  "20240101",
				EndDate:    "20180532",
			},
		},
		{
			name: "unknown field",
			params: &USFinancialIndicatorsParams{
				TSCode:     "AAPL",
				Period:     "20241231",
				ReportType: USFinancialIndicatorsReportTypeQ1,
				StartDate:  "20240101",
				EndDate:    "20241231",
				Fields: []string{
					USFinancialIndicatorsFieldTSCode,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &USFinancialIndicatorsParams{
				TSCode:     "AAPL",
				Period:     "20241231",
				ReportType: USFinancialIndicatorsReportTypeQ1,
				StartDate:  "20240101",
				EndDate:    "20241231",
				Fields:     []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.USFinancialIndicators(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestUSFinancialIndicatorsAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.USFinancialIndicators(context.Background(), &USFinancialIndicatorsParams{
		TSCode:     "AAPL",
		Period:     "20241231",
		ReportType: USFinancialIndicatorsReportTypeQ1,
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

func TestUSFinancialIndicatorsWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.USFinancialIndicators(context.Background(), &USFinancialIndicatorsParams{
		TSCode:     "AAPL",
		Period:     "20241231",
		ReportType: USFinancialIndicatorsReportTypeQ1,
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

func TestUSFinancialIndicatorsDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","end_date","ind_type","security_name_abbr","accounting_standards","notice_date","start_date","std_report_date","financial_date","currency","date_type","report_type","operate_income","operate_income_yoy","gross_profit","gross_profit_yoy","parent_holder_netprofit","parent_holder_netprofit_yoy","basic_eps","diluted_eps","gross_profit_ratio","net_profit_ratio","accounts_rece_tr","inventory_tr","total_assets_tr","accounts_rece_tdays","inventory_tdays","total_assets_tdays","roe_avg","roa","current_ratio","speed_ratio","ocf_liqdebt","debt_asset_ratio","equity_ratio","basic_eps_yoy","gross_profit_ratio_yoy","net_profit_ratio_yoy","roe_avg_yoy","roa_yoy","debt_asset_ratio_yoy","current_ratio_yoy","speed_ratio_yoy","currency_abbr","total_income","total_income_yoy","premium_income","premium_income_yoy","basic_eps_cs","basic_eps_cs_yoy","diluted_eps_cs","payout_ratio","capitial_ratio","roe","roe_yoy","debt_ratio","debt_ratio_yoy","net_interest_income","net_interest_income_yoy","diluted_eps_cs_yoy","loan_loss_provision","loan_loss_provision_yoy","loan_deposit","loan_equity","loan_assets","deposit_equity","deposit_assets","rol","rod"],"items":[["ts_code","end_date","ind_type","security_name_abbr","accounting_standards","notice_date","start_date","std_report_date","financial_date","currency","date_type","report_type","0.5",2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5,14.5,15.5,16.5,17.5,18.5,19.5,20.5,21.5,22.5,23.5,24.5,25.5,26.5,27.5,28.5,29.5,30.5,31.5,"currency_abbr",32.5,33.5,34.5,35.5,36.5,37.5,38.5,39.5,40.5,41.5,42.5,43.5,44.5,45.5,46.5,47.5,48.5,49.5,50.5,51.5,52.5,53.5,54.5,55.5,56.5]]}}`))
	})

	items, err := api.USFinancialIndicators(context.Background(), &USFinancialIndicatorsParams{
		TSCode:     "AAPL",
		Period:     "20241231",
		ReportType: USFinancialIndicatorsReportTypeQ1,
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

func TestUSFinancialIndicatorsDoesNotPaginate(t *testing.T) {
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

	if _, err := api.USFinancialIndicators(context.Background(), &USFinancialIndicatorsParams{
		TSCode:     "AAPL",
		Period:     "20241231",
		ReportType: USFinancialIndicatorsReportTypeQ1,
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

func TestUSFinancialIndicatorsInvalidRequestOption(t *testing.T) {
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

	params := &USFinancialIndicatorsParams{
		TSCode:     "AAPL",
		Period:     "20241231",
		ReportType: USFinancialIndicatorsReportTypeQ1,
		StartDate:  "20240101",
		EndDate:    "20241231",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.USFinancialIndicators(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestUSFinancialIndicatorsNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.USFinancialIndicators(context.Background(), nil); err == nil {
		t.Fatal("expected an error")
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}
