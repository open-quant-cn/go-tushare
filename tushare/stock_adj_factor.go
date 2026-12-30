package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the adj_factor response.
const (
	StockAdjFactorFieldTSCode    = "ts_code"
	StockAdjFactorFieldTradeDate = "trade_date"
	StockAdjFactorFieldAdjFactor = "adj_factor"
)

// Values accepted by the adj_factor API.
var StockAdjFactorFields = []string{
	StockAdjFactorFieldTSCode,
	StockAdjFactorFieldTradeDate,
	StockAdjFactorFieldAdjFactor,
}

// StockAdjFactorAPIName is the name of the adj_factor API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockAdjFactorAPIName = "adj_factor"

// StockAdjFactorParams holds the input parameters of the adj_factor API.
type StockAdjFactorParams struct {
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
func (p *StockAdjFactorParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("adj_factor: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(StockAdjFactorAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(StockAdjFactorAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockAdjFactorAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockAdjFactorFields, field) {
			return fmt.Errorf("adj_factor: unknown field %q", field)
		}
	}

	return nil
}

// StockAdjFactorItem is one row of the adj_factor response.
type StockAdjFactorItem struct {
	TSCode    string  `json:"ts_code"`
	TradeDate string  `json:"trade_date"`
	AdjFactor float64 `json:"adj_factor"`
}

// StockAdjFactorList is a list of adj_factor rows.
type StockAdjFactorList []*StockAdjFactorItem

// AdjustmentFactor returns the adjustment factors of the stocks, the whole
// history of a stock or the factors of every stock of a trading day. The
// parameters select the stocks and the trading days to fetch.
//
// API: adj_factor, see https://tushare.pro/document/2?doc_id=28.
// The API requires 2000 points and documents no row limit, so the request is
// not paginated. It documents no frequency limit and falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) AdjustmentFactor(ctx context.Context, params *StockAdjFactorParams, opts ...*RequestOption) (StockAdjFactorList, error) {
	if params == nil {
		params = &StockAdjFactorParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockAdjFactorAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockAdjFactorList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
