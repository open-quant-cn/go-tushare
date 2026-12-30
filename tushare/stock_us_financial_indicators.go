package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the us_fina_indicator response.
const (
	USFinancialIndicatorsFieldTSCode                   = "ts_code"
	USFinancialIndicatorsFieldEndDate                  = "end_date"
	USFinancialIndicatorsFieldIndType                  = "ind_type"
	USFinancialIndicatorsFieldSecurityNameAbbr         = "security_name_abbr"
	USFinancialIndicatorsFieldAccountingStandards      = "accounting_standards"
	USFinancialIndicatorsFieldNoticeDate               = "notice_date"
	USFinancialIndicatorsFieldStartDate                = "start_date"
	USFinancialIndicatorsFieldStdReportDate            = "std_report_date"
	USFinancialIndicatorsFieldFinancialDate            = "financial_date"
	USFinancialIndicatorsFieldCurrency                 = "currency"
	USFinancialIndicatorsFieldDateType                 = "date_type"
	USFinancialIndicatorsFieldReportType               = "report_type"
	USFinancialIndicatorsFieldOperateIncome            = "operate_income"
	USFinancialIndicatorsFieldOperateIncomeYoy         = "operate_income_yoy"
	USFinancialIndicatorsFieldGrossProfit              = "gross_profit"
	USFinancialIndicatorsFieldGrossProfitYoy           = "gross_profit_yoy"
	USFinancialIndicatorsFieldParentHolderNetprofit    = "parent_holder_netprofit"
	USFinancialIndicatorsFieldParentHolderNetprofitYoy = "parent_holder_netprofit_yoy"
	USFinancialIndicatorsFieldBasicEPS                 = "basic_eps"
	USFinancialIndicatorsFieldDilutedEPS               = "diluted_eps"
	USFinancialIndicatorsFieldGrossProfitRatio         = "gross_profit_ratio"
	USFinancialIndicatorsFieldNetProfitRatio           = "net_profit_ratio"
	USFinancialIndicatorsFieldAccountsReceTr           = "accounts_rece_tr"
	USFinancialIndicatorsFieldInventoryTr              = "inventory_tr"
	USFinancialIndicatorsFieldTotalAssetsTr            = "total_assets_tr"
	USFinancialIndicatorsFieldAccountsReceTdays        = "accounts_rece_tdays"
	USFinancialIndicatorsFieldInventoryTdays           = "inventory_tdays"
	USFinancialIndicatorsFieldTotalAssetsTdays         = "total_assets_tdays"
	USFinancialIndicatorsFieldROEAvg                   = "roe_avg"
	USFinancialIndicatorsFieldROA                      = "roa"
	USFinancialIndicatorsFieldCurrentRatio             = "current_ratio"
	USFinancialIndicatorsFieldSpeedRatio               = "speed_ratio"
	USFinancialIndicatorsFieldOcfLiqdebt               = "ocf_liqdebt"
	USFinancialIndicatorsFieldDebtAssetRatio           = "debt_asset_ratio"
	USFinancialIndicatorsFieldEquityRatio              = "equity_ratio"
	USFinancialIndicatorsFieldBasicEPSYoy              = "basic_eps_yoy"
	USFinancialIndicatorsFieldGrossProfitRatioYoy      = "gross_profit_ratio_yoy"
	USFinancialIndicatorsFieldNetProfitRatioYoy        = "net_profit_ratio_yoy"
	USFinancialIndicatorsFieldROEAvgYoy                = "roe_avg_yoy"
	USFinancialIndicatorsFieldROAYoy                   = "roa_yoy"
	USFinancialIndicatorsFieldDebtAssetRatioYoy        = "debt_asset_ratio_yoy"
	USFinancialIndicatorsFieldCurrentRatioYoy          = "current_ratio_yoy"
	USFinancialIndicatorsFieldSpeedRatioYoy            = "speed_ratio_yoy"
	USFinancialIndicatorsFieldCurrencyAbbr             = "currency_abbr"
	USFinancialIndicatorsFieldTotalIncome              = "total_income"
	USFinancialIndicatorsFieldTotalIncomeYoy           = "total_income_yoy"
	USFinancialIndicatorsFieldPremiumIncome            = "premium_income"
	USFinancialIndicatorsFieldPremiumIncomeYoy         = "premium_income_yoy"
	USFinancialIndicatorsFieldBasicEPSCs               = "basic_eps_cs"
	USFinancialIndicatorsFieldBasicEPSCsYoy            = "basic_eps_cs_yoy"
	USFinancialIndicatorsFieldDilutedEPSCs             = "diluted_eps_cs"
	USFinancialIndicatorsFieldPayoutRatio              = "payout_ratio"
	USFinancialIndicatorsFieldCapitialRatio            = "capitial_ratio"
	USFinancialIndicatorsFieldROE                      = "roe"
	USFinancialIndicatorsFieldROEYoy                   = "roe_yoy"
	USFinancialIndicatorsFieldDebtRatio                = "debt_ratio"
	USFinancialIndicatorsFieldDebtRatioYoy             = "debt_ratio_yoy"
	USFinancialIndicatorsFieldNetInterestIncome        = "net_interest_income"
	USFinancialIndicatorsFieldNetInterestIncomeYoy     = "net_interest_income_yoy"
	USFinancialIndicatorsFieldDilutedEPSCsYoy          = "diluted_eps_cs_yoy"
	USFinancialIndicatorsFieldLoanLossProvision        = "loan_loss_provision"
	USFinancialIndicatorsFieldLoanLossProvisionYoy     = "loan_loss_provision_yoy"
	USFinancialIndicatorsFieldLoanDeposit              = "loan_deposit"
	USFinancialIndicatorsFieldLoanEquity               = "loan_equity"
	USFinancialIndicatorsFieldLoanAssets               = "loan_assets"
	USFinancialIndicatorsFieldDepositEquity            = "deposit_equity"
	USFinancialIndicatorsFieldDepositAssets            = "deposit_assets"
	USFinancialIndicatorsFieldRol                      = "rol"
	USFinancialIndicatorsFieldRod                      = "rod"
)

// Values accepted by the us_fina_indicator API.
var (
	usFinancialIndicatorsReportTypes = []USFinancialIndicatorsReportType{USFinancialIndicatorsReportTypeQ1, USFinancialIndicatorsReportTypeQ2, USFinancialIndicatorsReportTypeQ3, USFinancialIndicatorsReportTypeQ4}
	usFinancialIndicatorsFields      = []string{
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
	}
)

// usFinancialIndicatorsAPIName is the name of the us_fina_indicator API, it also keys the
// rate limit declared by the API in apiRateLimits.
const usFinancialIndicatorsAPIName = "us_fina_indicator"

// USFinancialIndicatorsReportType is the type of the report period.
type USFinancialIndicatorsReportType string

// Values accepted by USFinancialIndicatorsReportType.
const (
	// USFinancialIndicatorsReportTypeQ1 is the first quarter report.
	USFinancialIndicatorsReportTypeQ1 USFinancialIndicatorsReportType = "Q1"
	// USFinancialIndicatorsReportTypeQ2 is the half year report.
	USFinancialIndicatorsReportTypeQ2 USFinancialIndicatorsReportType = "Q2"
	// USFinancialIndicatorsReportTypeQ3 is the third quarter report.
	USFinancialIndicatorsReportTypeQ3 USFinancialIndicatorsReportType = "Q3"
	// USFinancialIndicatorsReportTypeQ4 is the annual report.
	USFinancialIndicatorsReportTypeQ4 USFinancialIndicatorsReportType = "Q4"
)

// USFinancialIndicatorsParams holds the input parameters of the
// us_fina_indicator API. TSCode is required.
type USFinancialIndicatorsParams struct {
	// TSCode is the ticker of the US stock.
	TSCode string `json:"ts_code,omitempty"`
	// Period is the report period, formatted as YYYYMMDD.
	Period string `json:"period,omitempty"`
	// ReportType selects the type of the report period.
	ReportType USFinancialIndicatorsReportType `json:"report_type,omitempty"`
	// StartDate is the first report period of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last report period of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *USFinancialIndicatorsParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("us_fina_indicator: ts_code is required")
	}
	if err := validateDate(usFinancialIndicatorsAPIName, "period", p.Period); err != nil {
		return err
	}
	if p.ReportType != "" && !slices.Contains(usFinancialIndicatorsReportTypes, p.ReportType) {
		return fmt.Errorf("us_fina_indicator: invalid report_type %q", p.ReportType)
	}
	if err := validateDate(usFinancialIndicatorsAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(usFinancialIndicatorsAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(usFinancialIndicatorsFields, field) {
			return fmt.Errorf("us_fina_indicator: unknown field %q", field)
		}
	}

	return nil
}

// USFinancialIndicatorsItem is one row of the us_fina_indicator response.
type USFinancialIndicatorsItem struct {
	TSCode                   string  `json:"ts_code"`
	EndDate                  string  `json:"end_date"`
	IndType                  string  `json:"ind_type"`
	SecurityNameAbbr         string  `json:"security_name_abbr"`
	AccountingStandards      string  `json:"accounting_standards"`
	NoticeDate               string  `json:"notice_date"`
	StartDate                string  `json:"start_date"`
	StdReportDate            string  `json:"std_report_date"`
	FinancialDate            string  `json:"financial_date"`
	Currency                 string  `json:"currency"`
	DateType                 string  `json:"date_type"`
	ReportType               string  `json:"report_type"`
	OperateIncome            float64 `json:"operate_income"`
	OperateIncomeYoy         float64 `json:"operate_income_yoy"`
	GrossProfit              float64 `json:"gross_profit"`
	GrossProfitYoy           float64 `json:"gross_profit_yoy"`
	ParentHolderNetprofit    float64 `json:"parent_holder_netprofit"`
	ParentHolderNetprofitYoy float64 `json:"parent_holder_netprofit_yoy"`
	BasicEPS                 float64 `json:"basic_eps"`
	DilutedEPS               float64 `json:"diluted_eps"`
	GrossProfitRatio         float64 `json:"gross_profit_ratio"`
	NetProfitRatio           float64 `json:"net_profit_ratio"`
	AccountsReceTr           float64 `json:"accounts_rece_tr"`
	InventoryTr              float64 `json:"inventory_tr"`
	TotalAssetsTr            float64 `json:"total_assets_tr"`
	AccountsReceTdays        float64 `json:"accounts_rece_tdays"`
	InventoryTdays           float64 `json:"inventory_tdays"`
	TotalAssetsTdays         float64 `json:"total_assets_tdays"`
	ROEAvg                   float64 `json:"roe_avg"`
	ROA                      float64 `json:"roa"`
	CurrentRatio             float64 `json:"current_ratio"`
	SpeedRatio               float64 `json:"speed_ratio"`
	OcfLiqdebt               float64 `json:"ocf_liqdebt"`
	DebtAssetRatio           float64 `json:"debt_asset_ratio"`
	EquityRatio              float64 `json:"equity_ratio"`
	BasicEPSYoy              float64 `json:"basic_eps_yoy"`
	GrossProfitRatioYoy      float64 `json:"gross_profit_ratio_yoy"`
	NetProfitRatioYoy        float64 `json:"net_profit_ratio_yoy"`
	ROEAvgYoy                float64 `json:"roe_avg_yoy"`
	ROAYoy                   float64 `json:"roa_yoy"`
	DebtAssetRatioYoy        float64 `json:"debt_asset_ratio_yoy"`
	CurrentRatioYoy          float64 `json:"current_ratio_yoy"`
	SpeedRatioYoy            float64 `json:"speed_ratio_yoy"`
	CurrencyAbbr             string  `json:"currency_abbr"`
	TotalIncome              float64 `json:"total_income"`
	TotalIncomeYoy           float64 `json:"total_income_yoy"`
	PremiumIncome            float64 `json:"premium_income"`
	PremiumIncomeYoy         float64 `json:"premium_income_yoy"`
	BasicEPSCs               float64 `json:"basic_eps_cs"`
	BasicEPSCsYoy            float64 `json:"basic_eps_cs_yoy"`
	DilutedEPSCs             float64 `json:"diluted_eps_cs"`
	PayoutRatio              float64 `json:"payout_ratio"`
	CapitialRatio            float64 `json:"capitial_ratio"`
	ROE                      float64 `json:"roe"`
	ROEYoy                   float64 `json:"roe_yoy"`
	DebtRatio                float64 `json:"debt_ratio"`
	DebtRatioYoy             float64 `json:"debt_ratio_yoy"`
	NetInterestIncome        float64 `json:"net_interest_income"`
	NetInterestIncomeYoy     float64 `json:"net_interest_income_yoy"`
	DilutedEPSCsYoy          float64 `json:"diluted_eps_cs_yoy"`
	LoanLossProvision        float64 `json:"loan_loss_provision"`
	LoanLossProvisionYoy     float64 `json:"loan_loss_provision_yoy"`
	LoanDeposit              float64 `json:"loan_deposit"`
	LoanEquity               float64 `json:"loan_equity"`
	LoanAssets               float64 `json:"loan_assets"`
	DepositEquity            float64 `json:"deposit_equity"`
	DepositAssets            float64 `json:"deposit_assets"`
	Rol                      float64 `json:"rol"`
	Rod                      float64 `json:"rod"`
}

// USFinancialIndicatorsList is a list of us_fina_indicator rows.
type USFinancialIndicatorsList []*USFinancialIndicatorsItem

// USFinancialIndicators returns the financial indicators of a US stock.
//
// API: us_fina_indicator, see https://tushare.pro/document/2?doc_id=393.
// The API requires a separately granted permission and returns at most 200
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) USFinancialIndicators(ctx context.Context, params *USFinancialIndicatorsParams, opts ...*RequestOption) (USFinancialIndicatorsList, error) {
	if params == nil {
		params = &USFinancialIndicatorsParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: usFinancialIndicatorsAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(USFinancialIndicatorsList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
