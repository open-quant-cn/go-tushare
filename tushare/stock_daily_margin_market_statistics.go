package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the margin_mkt_d response.
const (
	StockDailyMarginMarketStatisticsFieldTradeDate              = "trade_date"
	StockDailyMarginMarketStatisticsFieldFinBalance             = "fin_balance"
	StockDailyMarginMarketStatisticsFieldSecBalance             = "sec_balance"
	StockDailyMarginMarketStatisticsFieldTotalBalance           = "total_balance"
	StockDailyMarginMarketStatisticsFieldBalanceRatio           = "balance_ratio"
	StockDailyMarginMarketStatisticsFieldFinBuyAmt              = "fin_buy_amt"
	StockDailyMarginMarketStatisticsFieldSecSellAmt             = "sec_sell_amt"
	StockDailyMarginMarketStatisticsFieldTotalTradeAmt          = "total_trade_amt"
	StockDailyMarginMarketStatisticsFieldTradeAmtRatio          = "trade_amt_ratio"
	StockDailyMarginMarketStatisticsFieldBrokerNum              = "broker_num"
	StockDailyMarginMarketStatisticsFieldBranchNum              = "branch_num"
	StockDailyMarginMarketStatisticsFieldIndividualInvestorNum  = "individual_investor_num"
	StockDailyMarginMarketStatisticsFieldInstitutionInvestorNum = "institution_investor_num"
	StockDailyMarginMarketStatisticsFieldTradingInvestorNum     = "trading_investor_num"
	StockDailyMarginMarketStatisticsFieldDebtInvestorNum        = "debt_investor_num"
	StockDailyMarginMarketStatisticsFieldCollateralSecMcap      = "collateral_sec_mcap"
	StockDailyMarginMarketStatisticsFieldCollateralCash         = "collateral_cash"
	StockDailyMarginMarketStatisticsFieldCollateralTotal        = "collateral_total"
	StockDailyMarginMarketStatisticsFieldMaintenanceRatio       = "maintenance_ratio"
)

// Values accepted by the margin_mkt_d API.
var StockDailyMarginMarketStatisticsFields = []string{
	StockDailyMarginMarketStatisticsFieldTradeDate,
	StockDailyMarginMarketStatisticsFieldFinBalance,
	StockDailyMarginMarketStatisticsFieldSecBalance,
	StockDailyMarginMarketStatisticsFieldTotalBalance,
	StockDailyMarginMarketStatisticsFieldBalanceRatio,
	StockDailyMarginMarketStatisticsFieldFinBuyAmt,
	StockDailyMarginMarketStatisticsFieldSecSellAmt,
	StockDailyMarginMarketStatisticsFieldTotalTradeAmt,
	StockDailyMarginMarketStatisticsFieldTradeAmtRatio,
	StockDailyMarginMarketStatisticsFieldBrokerNum,
	StockDailyMarginMarketStatisticsFieldBranchNum,
	StockDailyMarginMarketStatisticsFieldIndividualInvestorNum,
	StockDailyMarginMarketStatisticsFieldInstitutionInvestorNum,
	StockDailyMarginMarketStatisticsFieldTradingInvestorNum,
	StockDailyMarginMarketStatisticsFieldDebtInvestorNum,
	StockDailyMarginMarketStatisticsFieldCollateralSecMcap,
	StockDailyMarginMarketStatisticsFieldCollateralCash,
	StockDailyMarginMarketStatisticsFieldCollateralTotal,
	StockDailyMarginMarketStatisticsFieldMaintenanceRatio,
}

// StockDailyMarginMarketStatisticsAPIName is the name of the margin_mkt_d API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockDailyMarginMarketStatisticsAPIName = "margin_mkt_d"

// StockDailyMarginMarketStatisticsParams holds the input parameters of the margin_mkt_d API.
// Every parameter is optional.
type StockDailyMarginMarketStatisticsParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockDailyMarginMarketStatisticsParams) validate() error {
	if err := validateDate(StockDailyMarginMarketStatisticsAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(StockDailyMarginMarketStatisticsAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockDailyMarginMarketStatisticsAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockDailyMarginMarketStatisticsFields, field) {
			return fmt.Errorf("margin_mkt_d: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyMarginMarketStatisticsItem is one row of the margin_mkt_d response.
type StockDailyMarginMarketStatisticsItem struct {
	TradeDate              string  `json:"trade_date"`
	FinBalance             float64 `json:"fin_balance"`
	SecBalance             float64 `json:"sec_balance"`
	TotalBalance           float64 `json:"total_balance"`
	BalanceRatio           float64 `json:"balance_ratio"`
	FinBuyAmt              float64 `json:"fin_buy_amt"`
	SecSellAmt             float64 `json:"sec_sell_amt"`
	TotalTradeAmt          float64 `json:"total_trade_amt"`
	TradeAmtRatio          float64 `json:"trade_amt_ratio"`
	BrokerNum              string  `json:"broker_num"`
	BranchNum              string  `json:"branch_num"`
	IndividualInvestorNum  string  `json:"individual_investor_num"`
	InstitutionInvestorNum string  `json:"institution_investor_num"`
	TradingInvestorNum     string  `json:"trading_investor_num"`
	DebtInvestorNum        string  `json:"debt_investor_num"`
	CollateralSecMcap      float64 `json:"collateral_sec_mcap"`
	CollateralCash         float64 `json:"collateral_cash"`
	CollateralTotal        float64 `json:"collateral_total"`
	MaintenanceRatio       float64 `json:"maintenance_ratio"`
}

// StockDailyMarginMarketStatisticsList is a list of margin_mkt_d rows.
type StockDailyMarginMarketStatisticsList []*StockDailyMarginMarketStatisticsItem

// DailyMarginMarketStatistics returns the daily market indicators of the
// margin trading disclosed by China Securities Index, the data starts in
// October 2012 and the previous trading day is updated before 20:00.
//
// API: margin_mkt_d, see https://tushare.pro/document/2?doc_id=539.
// The API requires 6000 points and returns at most 4000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyMarginMarketStatistics(ctx context.Context, params *StockDailyMarginMarketStatisticsParams, opts ...*RequestOption) (StockDailyMarginMarketStatisticsList, error) {
	if params == nil {
		params = &StockDailyMarginMarketStatisticsParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockDailyMarginMarketStatisticsAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyMarginMarketStatisticsList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
