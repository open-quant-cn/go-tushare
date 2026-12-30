package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the moneyflow response.
const (
	StockDailyStockMoneyFlowFieldTSCode        = "ts_code"
	StockDailyStockMoneyFlowFieldTradeDate     = "trade_date"
	StockDailyStockMoneyFlowFieldBuySmVol      = "buy_sm_vol"
	StockDailyStockMoneyFlowFieldBuySmAmount   = "buy_sm_amount"
	StockDailyStockMoneyFlowFieldSellSmVol     = "sell_sm_vol"
	StockDailyStockMoneyFlowFieldSellSmAmount  = "sell_sm_amount"
	StockDailyStockMoneyFlowFieldBuyMdVol      = "buy_md_vol"
	StockDailyStockMoneyFlowFieldBuyMdAmount   = "buy_md_amount"
	StockDailyStockMoneyFlowFieldSellMdVol     = "sell_md_vol"
	StockDailyStockMoneyFlowFieldSellMdAmount  = "sell_md_amount"
	StockDailyStockMoneyFlowFieldBuyLgVol      = "buy_lg_vol"
	StockDailyStockMoneyFlowFieldBuyLgAmount   = "buy_lg_amount"
	StockDailyStockMoneyFlowFieldSellLgVol     = "sell_lg_vol"
	StockDailyStockMoneyFlowFieldSellLgAmount  = "sell_lg_amount"
	StockDailyStockMoneyFlowFieldBuyElgVol     = "buy_elg_vol"
	StockDailyStockMoneyFlowFieldBuyElgAmount  = "buy_elg_amount"
	StockDailyStockMoneyFlowFieldSellElgVol    = "sell_elg_vol"
	StockDailyStockMoneyFlowFieldSellElgAmount = "sell_elg_amount"
	StockDailyStockMoneyFlowFieldNetMfVol      = "net_mf_vol"
	StockDailyStockMoneyFlowFieldNetMfAmount   = "net_mf_amount"
)

// Values accepted by the moneyflow API.
var StockDailyStockMoneyFlowFields = []string{
	StockDailyStockMoneyFlowFieldTSCode,
	StockDailyStockMoneyFlowFieldTradeDate,
	StockDailyStockMoneyFlowFieldBuySmVol,
	StockDailyStockMoneyFlowFieldBuySmAmount,
	StockDailyStockMoneyFlowFieldSellSmVol,
	StockDailyStockMoneyFlowFieldSellSmAmount,
	StockDailyStockMoneyFlowFieldBuyMdVol,
	StockDailyStockMoneyFlowFieldBuyMdAmount,
	StockDailyStockMoneyFlowFieldSellMdVol,
	StockDailyStockMoneyFlowFieldSellMdAmount,
	StockDailyStockMoneyFlowFieldBuyLgVol,
	StockDailyStockMoneyFlowFieldBuyLgAmount,
	StockDailyStockMoneyFlowFieldSellLgVol,
	StockDailyStockMoneyFlowFieldSellLgAmount,
	StockDailyStockMoneyFlowFieldBuyElgVol,
	StockDailyStockMoneyFlowFieldBuyElgAmount,
	StockDailyStockMoneyFlowFieldSellElgVol,
	StockDailyStockMoneyFlowFieldSellElgAmount,
	StockDailyStockMoneyFlowFieldNetMfVol,
	StockDailyStockMoneyFlowFieldNetMfAmount,
}

// StockDailyStockMoneyFlowAPIName is the name of the moneyflow API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockDailyStockMoneyFlowAPIName = "moneyflow"

// StockDailyStockMoneyFlowParams holds the input parameters of the moneyflow API.
// At least one of TSCode, TradeDate, StartDate and EndDate is required.
type StockDailyStockMoneyFlowParams struct {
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
func (p *StockDailyStockMoneyFlowParams) validate() error {
	if p.TSCode == "" && p.TradeDate == "" && p.StartDate == "" && p.EndDate == "" {
		return fmt.Errorf("moneyflow: at least one of ts_code, trade_date, start_date and end_date is required")
	}
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("moneyflow: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(StockDailyStockMoneyFlowAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(StockDailyStockMoneyFlowAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockDailyStockMoneyFlowAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockDailyStockMoneyFlowFields, field) {
			return fmt.Errorf("moneyflow: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyStockMoneyFlowItem is one row of the moneyflow response.
type StockDailyStockMoneyFlowItem struct {
	TSCode        string  `json:"ts_code"`
	TradeDate     string  `json:"trade_date"`
	BuySmVol      int     `json:"buy_sm_vol"`
	BuySmAmount   float64 `json:"buy_sm_amount"`
	SellSmVol     int     `json:"sell_sm_vol"`
	SellSmAmount  float64 `json:"sell_sm_amount"`
	BuyMdVol      int     `json:"buy_md_vol"`
	BuyMdAmount   float64 `json:"buy_md_amount"`
	SellMdVol     int     `json:"sell_md_vol"`
	SellMdAmount  float64 `json:"sell_md_amount"`
	BuyLgVol      int     `json:"buy_lg_vol"`
	BuyLgAmount   float64 `json:"buy_lg_amount"`
	SellLgVol     int     `json:"sell_lg_vol"`
	SellLgAmount  float64 `json:"sell_lg_amount"`
	BuyElgVol     int     `json:"buy_elg_vol"`
	BuyElgAmount  float64 `json:"buy_elg_amount"`
	SellElgVol    int     `json:"sell_elg_vol"`
	SellElgAmount float64 `json:"sell_elg_amount"`
	NetMfVol      int     `json:"net_mf_vol"`
	NetMfAmount   float64 `json:"net_mf_amount"`
}

// StockDailyStockMoneyFlowList is a list of moneyflow rows.
type StockDailyStockMoneyFlowList []*StockDailyStockMoneyFlowItem

// DailyStockMoneyFlow returns the daily money flow of the A shares of the
// Shanghai and the Shenzhen exchanges, the data starts in 2010.
//
// API: moneyflow, see https://tushare.pro/document/2?doc_id=170.
// The API requires 2000 points, throttles the requests of the base points
// without documenting the number and returns at most 6000 rows per request
// with no limit on the total. It documents no limit and offset, so the
// request is not paginated, and it falls back to the base rate limit of the
// client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyStockMoneyFlow(ctx context.Context, params *StockDailyStockMoneyFlowParams, opts ...*RequestOption) (StockDailyStockMoneyFlowList, error) {
	if params == nil {
		params = &StockDailyStockMoneyFlowParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockDailyStockMoneyFlowAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyStockMoneyFlowList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
