package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the stk_funding_kofia response.
const (
	KRStockMarketFundingFieldTradeDate             = "trade_date"
	KRStockMarketFundingFieldInvestorDeposits      = "investor_deposits"
	KRStockMarketFundingFieldInvestorDepositsDeriv = "investor_deposits_deriv"
	KRStockMarketFundingFieldRpSalesBalance        = "rp_sales_balance"
	KRStockMarketFundingFieldBrokerageReceivables  = "brokerage_receivables"
	KRStockMarketFundingFieldLiquidatedAmount      = "liquidated_amount"
	KRStockMarketFundingFieldLiqToRecvRatio        = "liq_to_recv_ratio"
)

// Values accepted by the stk_funding_kofia API.
var KrStockMarketFundingFields = []string{
	KRStockMarketFundingFieldTradeDate,
	KRStockMarketFundingFieldInvestorDeposits,
	KRStockMarketFundingFieldInvestorDepositsDeriv,
	KRStockMarketFundingFieldRpSalesBalance,
	KRStockMarketFundingFieldBrokerageReceivables,
	KRStockMarketFundingFieldLiquidatedAmount,
	KRStockMarketFundingFieldLiqToRecvRatio,
}

// KrStockMarketFundingAPIName is the name of the stk_funding_kofia API, it also keys the
// rate limit declared by the API in apiRateLimits.
const KrStockMarketFundingAPIName = "stk_funding_kofia"

// KRStockMarketFundingParams holds the input parameters of the stk_funding_kofia API.
// Every parameter is optional.
type KRStockMarketFundingParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *KRStockMarketFundingParams) validate() error {
	if err := validateDate(KrStockMarketFundingAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(KrStockMarketFundingAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(KrStockMarketFundingAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(KrStockMarketFundingFields, field) {
			return fmt.Errorf("stk_funding_kofia: unknown field %q", field)
		}
	}

	return nil
}

// KRStockMarketFundingItem is one row of the stk_funding_kofia response.
type KRStockMarketFundingItem struct {
	TradeDate             string  `json:"trade_date"`
	InvestorDeposits      float64 `json:"investor_deposits"`
	InvestorDepositsDeriv float64 `json:"investor_deposits_deriv"`
	RpSalesBalance        float64 `json:"rp_sales_balance"`
	BrokerageReceivables  float64 `json:"brokerage_receivables"`
	LiquidatedAmount      float64 `json:"liquidated_amount"`
	LiqToRecvRatio        float64 `json:"liq_to_recv_ratio"`
}

// KRStockMarketFundingList is a list of stk_funding_kofia rows.
type KRStockMarketFundingList []*KRStockMarketFundingItem

// KRStockMarketFunding returns the funding details of the Korean stock market.
//
// API: stk_funding_kofia, see https://tushare.pro/document/2?doc_id=510.
// The API requires 5000 points and returns at most 3000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) KRStockMarketFunding(ctx context.Context, params *KRStockMarketFundingParams, opts ...*RequestOption) (KRStockMarketFundingList, error) {
	if params == nil {
		params = &KRStockMarketFundingParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: KrStockMarketFundingAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(KRStockMarketFundingList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
