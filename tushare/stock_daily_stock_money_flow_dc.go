package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the moneyflow_dc response.
const (
	StockDailyStockMoneyFlowDCFieldTradeDate        = "trade_date"
	StockDailyStockMoneyFlowDCFieldTSCode           = "ts_code"
	StockDailyStockMoneyFlowDCFieldName             = "name"
	StockDailyStockMoneyFlowDCFieldPctChange        = "pct_change"
	StockDailyStockMoneyFlowDCFieldClose            = "close"
	StockDailyStockMoneyFlowDCFieldNetAmount        = "net_amount"
	StockDailyStockMoneyFlowDCFieldNetAmountRate    = "net_amount_rate"
	StockDailyStockMoneyFlowDCFieldBuyElgAmount     = "buy_elg_amount"
	StockDailyStockMoneyFlowDCFieldBuyElgAmountRate = "buy_elg_amount_rate"
	StockDailyStockMoneyFlowDCFieldBuyLgAmount      = "buy_lg_amount"
	StockDailyStockMoneyFlowDCFieldBuyLgAmountRate  = "buy_lg_amount_rate"
	StockDailyStockMoneyFlowDCFieldBuyMdAmount      = "buy_md_amount"
	StockDailyStockMoneyFlowDCFieldBuyMdAmountRate  = "buy_md_amount_rate"
	StockDailyStockMoneyFlowDCFieldBuySmAmount      = "buy_sm_amount"
	StockDailyStockMoneyFlowDCFieldBuySmAmountRate  = "buy_sm_amount_rate"
)

// Values accepted by the moneyflow_dc API.
var StockDailyStockMoneyFlowDCFields = []string{
	StockDailyStockMoneyFlowDCFieldTradeDate,
	StockDailyStockMoneyFlowDCFieldTSCode,
	StockDailyStockMoneyFlowDCFieldName,
	StockDailyStockMoneyFlowDCFieldPctChange,
	StockDailyStockMoneyFlowDCFieldClose,
	StockDailyStockMoneyFlowDCFieldNetAmount,
	StockDailyStockMoneyFlowDCFieldNetAmountRate,
	StockDailyStockMoneyFlowDCFieldBuyElgAmount,
	StockDailyStockMoneyFlowDCFieldBuyElgAmountRate,
	StockDailyStockMoneyFlowDCFieldBuyLgAmount,
	StockDailyStockMoneyFlowDCFieldBuyLgAmountRate,
	StockDailyStockMoneyFlowDCFieldBuyMdAmount,
	StockDailyStockMoneyFlowDCFieldBuyMdAmountRate,
	StockDailyStockMoneyFlowDCFieldBuySmAmount,
	StockDailyStockMoneyFlowDCFieldBuySmAmountRate,
}

// StockDailyStockMoneyFlowDCAPIName is the name of the moneyflow_dc API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockDailyStockMoneyFlowDCAPIName = "moneyflow_dc"

// StockDailyStockMoneyFlowDCParams holds the input parameters of the moneyflow_dc API.
// Every parameter is optional.
type StockDailyStockMoneyFlowDCParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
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
func (p *StockDailyStockMoneyFlowDCParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("moneyflow_dc: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(StockDailyStockMoneyFlowDCAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(StockDailyStockMoneyFlowDCAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockDailyStockMoneyFlowDCAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockDailyStockMoneyFlowDCFields, field) {
			return fmt.Errorf("moneyflow_dc: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyStockMoneyFlowDCItem is one row of the moneyflow_dc response.
type StockDailyStockMoneyFlowDCItem struct {
	TradeDate        string  `json:"trade_date"`
	TSCode           string  `json:"ts_code"`
	Name             string  `json:"name"`
	PctChange        float64 `json:"pct_change"`
	Close            float64 `json:"close"`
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

// StockDailyStockMoneyFlowDCList is a list of moneyflow_dc rows.
type StockDailyStockMoneyFlowDCList []*StockDailyStockMoneyFlowDCItem

// DailyStockMoneyFlowDC returns the daily money flow of the stocks published
// by East Money, the data starts on 20230911 and is updated after the market
// closes.
//
// API: moneyflow_dc, see https://tushare.pro/document/2?doc_id=349.
// The API requires 5000 points and returns at most 6000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyStockMoneyFlowDC(ctx context.Context, params *StockDailyStockMoneyFlowDCParams, opts ...*RequestOption) (StockDailyStockMoneyFlowDCList, error) {
	if params == nil {
		params = &StockDailyStockMoneyFlowDCParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockDailyStockMoneyFlowDCAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyStockMoneyFlowDCList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
