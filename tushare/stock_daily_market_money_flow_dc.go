package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the moneyflow_mkt_dc response.
const (
	StockDailyMarketMoneyFlowDCFieldTradeDate        = "trade_date"
	StockDailyMarketMoneyFlowDCFieldCloseSh          = "close_sh"
	StockDailyMarketMoneyFlowDCFieldPctChangeSh      = "pct_change_sh"
	StockDailyMarketMoneyFlowDCFieldCloseSz          = "close_sz"
	StockDailyMarketMoneyFlowDCFieldPctChangeSz      = "pct_change_sz"
	StockDailyMarketMoneyFlowDCFieldNetAmount        = "net_amount"
	StockDailyMarketMoneyFlowDCFieldNetAmountRate    = "net_amount_rate"
	StockDailyMarketMoneyFlowDCFieldBuyElgAmount     = "buy_elg_amount"
	StockDailyMarketMoneyFlowDCFieldBuyElgAmountRate = "buy_elg_amount_rate"
	StockDailyMarketMoneyFlowDCFieldBuyLgAmount      = "buy_lg_amount"
	StockDailyMarketMoneyFlowDCFieldBuyLgAmountRate  = "buy_lg_amount_rate"
	StockDailyMarketMoneyFlowDCFieldBuyMdAmount      = "buy_md_amount"
	StockDailyMarketMoneyFlowDCFieldBuyMdAmountRate  = "buy_md_amount_rate"
	StockDailyMarketMoneyFlowDCFieldBuySmAmount      = "buy_sm_amount"
	StockDailyMarketMoneyFlowDCFieldBuySmAmountRate  = "buy_sm_amount_rate"
)

// Values accepted by the moneyflow_mkt_dc API.
var StockDailyMarketMoneyFlowDCFields = []string{
	StockDailyMarketMoneyFlowDCFieldTradeDate,
	StockDailyMarketMoneyFlowDCFieldCloseSh,
	StockDailyMarketMoneyFlowDCFieldPctChangeSh,
	StockDailyMarketMoneyFlowDCFieldCloseSz,
	StockDailyMarketMoneyFlowDCFieldPctChangeSz,
	StockDailyMarketMoneyFlowDCFieldNetAmount,
	StockDailyMarketMoneyFlowDCFieldNetAmountRate,
	StockDailyMarketMoneyFlowDCFieldBuyElgAmount,
	StockDailyMarketMoneyFlowDCFieldBuyElgAmountRate,
	StockDailyMarketMoneyFlowDCFieldBuyLgAmount,
	StockDailyMarketMoneyFlowDCFieldBuyLgAmountRate,
	StockDailyMarketMoneyFlowDCFieldBuyMdAmount,
	StockDailyMarketMoneyFlowDCFieldBuyMdAmountRate,
	StockDailyMarketMoneyFlowDCFieldBuySmAmount,
	StockDailyMarketMoneyFlowDCFieldBuySmAmountRate,
}

// StockDailyMarketMoneyFlowDCAPIName is the name of the moneyflow_mkt_dc API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockDailyMarketMoneyFlowDCAPIName = "moneyflow_mkt_dc"

// StockDailyMarketMoneyFlowDCParams holds the input parameters of the moneyflow_mkt_dc API.
// Every parameter is optional.
type StockDailyMarketMoneyFlowDCParams struct {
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
func (p *StockDailyMarketMoneyFlowDCParams) validate() error {
	if err := validateDate(StockDailyMarketMoneyFlowDCAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(StockDailyMarketMoneyFlowDCAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockDailyMarketMoneyFlowDCAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockDailyMarketMoneyFlowDCFields, field) {
			return fmt.Errorf("moneyflow_mkt_dc: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyMarketMoneyFlowDCItem is one row of the moneyflow_mkt_dc response.
type StockDailyMarketMoneyFlowDCItem struct {
	TradeDate        string  `json:"trade_date"`
	CloseSh          float64 `json:"close_sh"`
	PctChangeSh      float64 `json:"pct_change_sh"`
	CloseSz          float64 `json:"close_sz"`
	PctChangeSz      float64 `json:"pct_change_sz"`
	NetAmount        float64 `json:"net_amount"`
	NetAmountRate    float64 `json:"net_amount_rate"`
	BuyElgAmount     float64 `json:"buy_elg_amount"`
	BuyElgAmountRate float64 `json:"buy_elg_amount_rate"`
	BuyLgAmount      float64 `json:"buy_lg_amount"`
	BuyLgAmountRate  float64 `json:"buy_lg_amount_rate"`
	BuyMdAmount      float64 `json:"buy_md_amount"`
	BuyMdAmountRate  float64 `json:"buy_md_amount_rate"`
	BuySmAmount      float64 `json:"buy_sm_amount"`
	BuySmAmountRate  float64 `json:"buy_sm_amount_rate"`
}

// StockDailyMarketMoneyFlowDCList is a list of moneyflow_mkt_dc rows.
type StockDailyMarketMoneyFlowDCList []*StockDailyMarketMoneyFlowDCItem

// DailyMarketMoneyFlowDC returns the daily money flow of the whole market
// published by East Money, the data is updated after the market closes.
//
// API: moneyflow_mkt_dc, see https://tushare.pro/document/2?doc_id=345.
// The API can be tried with 120 points and requires 6000 points for the full
// access, it returns at most 3000 rows per request. It documents no limit and
// offset, so the request is not paginated, and no frequency limit, so it
// falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyMarketMoneyFlowDC(ctx context.Context, params *StockDailyMarketMoneyFlowDCParams, opts ...*RequestOption) (StockDailyMarketMoneyFlowDCList, error) {
	if params == nil {
		params = &StockDailyMarketMoneyFlowDCParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockDailyMarketMoneyFlowDCAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyMarketMoneyFlowDCList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
