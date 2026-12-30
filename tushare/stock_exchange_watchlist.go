package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the stk_alert response.
const (
	StockExchangeWatchlistFieldTSCode    = "ts_code"
	StockExchangeWatchlistFieldName      = "name"
	StockExchangeWatchlistFieldStartDate = "start_date"
	StockExchangeWatchlistFieldEndDate   = "end_date"
	StockExchangeWatchlistFieldType      = "type"
)

// Values accepted by the stk_alert API.
var StockExchangeWatchlistFields = []string{
	StockExchangeWatchlistFieldTSCode,
	StockExchangeWatchlistFieldName,
	StockExchangeWatchlistFieldStartDate,
	StockExchangeWatchlistFieldEndDate,
	StockExchangeWatchlistFieldType,
}

// StockExchangeWatchlistAPIName is the name of the stk_alert API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockExchangeWatchlistAPIName = "stk_alert"

// StockExchangeWatchlistParams holds the input parameters of the stk_alert API.
// Every parameter is optional.
type StockExchangeWatchlistParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the first day of the exchange watchlist, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockExchangeWatchlistParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("stk_alert: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(StockExchangeWatchlistAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(StockExchangeWatchlistAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockExchangeWatchlistAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockExchangeWatchlistFields, field) {
			return fmt.Errorf("stk_alert: unknown field %q", field)
		}
	}

	return nil
}

// StockExchangeWatchlistItem is one row of the stk_alert response.
type StockExchangeWatchlistItem struct {
	TSCode    string `json:"ts_code"`
	Name      string `json:"name"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Type      string `json:"type"`
}

// StockExchangeWatchlistList is a list of stk_alert rows.
type StockExchangeWatchlistList []*StockExchangeWatchlistItem

// ExchangeWatchlist returns the securities the exchanges publish a watchlist for
// every day. The parameters select the stocks and the days to fetch, every
// parameter is optional.
//
// API: stk_alert, see https://tushare.pro/document/2?doc_id=453.
// The API requires 6000 points and returns at most 1000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) ExchangeWatchlist(ctx context.Context, params *StockExchangeWatchlistParams, opts ...*RequestOption) (StockExchangeWatchlistList, error) {
	if params == nil {
		params = &StockExchangeWatchlistParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockExchangeWatchlistAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockExchangeWatchlistList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
