package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the stk_high_shock response.
const (
	StockSevereAbnormalMovementFieldTSCode      = "ts_code"
	StockSevereAbnormalMovementFieldTradeDate   = "trade_date"
	StockSevereAbnormalMovementFieldName        = "name"
	StockSevereAbnormalMovementFieldTradeMarket = "trade_market"
	StockSevereAbnormalMovementFieldReason      = "reason"
	StockSevereAbnormalMovementFieldPeriod      = "period"
)

// Values accepted by the stk_high_shock API.
var stockSevereAbnormalMovementFields = []string{
	StockSevereAbnormalMovementFieldTSCode,
	StockSevereAbnormalMovementFieldTradeDate,
	StockSevereAbnormalMovementFieldName,
	StockSevereAbnormalMovementFieldTradeMarket,
	StockSevereAbnormalMovementFieldReason,
	StockSevereAbnormalMovementFieldPeriod,
}

// stockSevereAbnormalMovementAPIName is the name of the stk_high_shock API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockSevereAbnormalMovementAPIName = "stk_high_shock"

// StockSevereAbnormalMovementParams holds the input parameters of the stk_high_shock API.
// Every parameter is optional.
type StockSevereAbnormalMovementParams struct {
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
func (p *StockSevereAbnormalMovementParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("stk_high_shock: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(stockSevereAbnormalMovementAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(stockSevereAbnormalMovementAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockSevereAbnormalMovementAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockSevereAbnormalMovementFields, field) {
			return fmt.Errorf("stk_high_shock: unknown field %q", field)
		}
	}

	return nil
}

// StockSevereAbnormalMovementItem is one row of the stk_high_shock response.
type StockSevereAbnormalMovementItem struct {
	TSCode      string `json:"ts_code"`
	TradeDate   string `json:"trade_date"`
	Name        string `json:"name"`
	TradeMarket string `json:"trade_market"`
	Reason      string `json:"reason"`
	Period      string `json:"period"`
}

// StockSevereAbnormalMovementList is a list of stk_high_shock rows.
type StockSevereAbnormalMovementList []*StockSevereAbnormalMovementItem

// StockSevereAbnormalMovement returns the severe abnormal movements of the stock
// trading published by the exchanges every day. The parameters select the stocks
// and the trading days to fetch, every parameter is optional.
//
// API: stk_high_shock, see https://tushare.pro/document/2?doc_id=452.
// The API requires 6000 points and returns at most 1000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) StockSevereAbnormalMovement(ctx context.Context, params *StockSevereAbnormalMovementParams, opts ...*RequestOption) (StockSevereAbnormalMovementList, error) {
	if params == nil {
		params = &StockSevereAbnormalMovementParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockSevereAbnormalMovementAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockSevereAbnormalMovementList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
