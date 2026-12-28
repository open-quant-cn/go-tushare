package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fgn_hold response.
const (
	StockForeignInvestorHoldingFieldTSCode    = "ts_code"
	StockForeignInvestorHoldingFieldTradeDate = "trade_date"
	StockForeignInvestorHoldingFieldExchange  = "exchange"
	StockForeignInvestorHoldingFieldHoldVol   = "hold_vol"
	StockForeignInvestorHoldingFieldHoldRatio = "hold_ratio"
)

// Values accepted by the fgn_hold API.
var stockForeignInvestorHoldingFields = []string{
	StockForeignInvestorHoldingFieldTSCode,
	StockForeignInvestorHoldingFieldTradeDate,
	StockForeignInvestorHoldingFieldExchange,
	StockForeignInvestorHoldingFieldHoldVol,
	StockForeignInvestorHoldingFieldHoldRatio,
}

// stockForeignInvestorHoldingAPIName is the name of the fgn_hold API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockForeignInvestorHoldingAPIName = "fgn_hold"

// stockForeignInvestorHoldingExchanges are the exchanges accepted by the fgn_hold API.
var stockForeignInvestorHoldingExchanges = []Exchange{
	ExchangeSSE,
	ExchangeSZSE,
	ExchangeBSE,
}

// StockForeignInvestorHoldingParams holds the input parameters of the fgn_hold API.
// Every parameter is optional.
type StockForeignInvestorHoldingParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Exchange selects the exchange of the stock.
	Exchange Exchange `json:"exchange,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockForeignInvestorHoldingParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("fgn_hold: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(stockForeignInvestorHoldingAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(stockForeignInvestorHoldingAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockForeignInvestorHoldingAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if p.Exchange != "" && !slices.Contains(stockForeignInvestorHoldingExchanges, p.Exchange) {
		return fmt.Errorf("fgn_hold: invalid exchange %q", p.Exchange)
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockForeignInvestorHoldingFields, field) {
			return fmt.Errorf("fgn_hold: unknown field %q", field)
		}
	}

	return nil
}

// StockForeignInvestorHoldingItem is one row of the fgn_hold response.
type StockForeignInvestorHoldingItem struct {
	TSCode    string   `json:"ts_code"`
	TradeDate string   `json:"trade_date"`
	Exchange  Exchange `json:"exchange"`
	HoldVol   float64  `json:"hold_vol"`
	HoldRatio float64  `json:"hold_ratio"`
}

// StockForeignInvestorHoldingList is a list of fgn_hold rows.
type StockForeignInvestorHoldingList []*StockForeignInvestorHoldingItem

// ForeignInvestorHolding returns the holdings of the foreign investors disclosed
// by the exchanges. The parameters select the stocks, the trading days and the
// exchanges to fetch, every parameter is optional.
//
// API: fgn_hold, see https://tushare.pro/document/2?doc_id=559.
// The API requires 6000 points, is updated at 18:00 on the trading days and
// returns at most 3000 rows per request. It documents no limit and offset, so the
// request is not paginated, and no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) ForeignInvestorHolding(ctx context.Context, params *StockForeignInvestorHoldingParams, opts ...*RequestOption) (StockForeignInvestorHoldingList, error) {
	if params == nil {
		params = &StockForeignInvestorHoldingParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockForeignInvestorHoldingAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockForeignInvestorHoldingList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
