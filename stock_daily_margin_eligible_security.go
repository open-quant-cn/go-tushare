package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the margin_secs response.
const (
	StockDailyMarginEligibleSecurityFieldTradeDate = "trade_date"
	StockDailyMarginEligibleSecurityFieldTSCode    = "ts_code"
	StockDailyMarginEligibleSecurityFieldName      = "name"
	StockDailyMarginEligibleSecurityFieldExchange  = "exchange"
)

// Values accepted by the margin_secs API.
var stockDailyMarginEligibleSecurityFields = []string{
	StockDailyMarginEligibleSecurityFieldTradeDate,
	StockDailyMarginEligibleSecurityFieldTSCode,
	StockDailyMarginEligibleSecurityFieldName,
	StockDailyMarginEligibleSecurityFieldExchange,
}

// stockDailyMarginEligibleSecurityAPIName is the name of the margin_secs API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockDailyMarginEligibleSecurityAPIName = "margin_secs"

// stockDailyMarginEligibleSecurityExchanges are the exchanges accepted by the margin_secs API.
var stockDailyMarginEligibleSecurityExchanges = []Exchange{
	ExchangeSSE,
	ExchangeSZSE,
	ExchangeBSE,
}

// StockDailyMarginEligibleSecurityParams holds the input parameters of the margin_secs API.
// Every parameter is optional.
type StockDailyMarginEligibleSecurityParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// Exchange selects the exchange of the securities.
	Exchange Exchange `json:"exchange,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockDailyMarginEligibleSecurityParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("margin_secs: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(stockDailyMarginEligibleSecurityAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if p.Exchange != "" && !slices.Contains(stockDailyMarginEligibleSecurityExchanges, p.Exchange) {
		return fmt.Errorf("margin_secs: invalid exchange %q", p.Exchange)
	}
	if err := validateDate(stockDailyMarginEligibleSecurityAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockDailyMarginEligibleSecurityAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockDailyMarginEligibleSecurityFields, field) {
			return fmt.Errorf("margin_secs: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyMarginEligibleSecurityItem is one row of the margin_secs response.
type StockDailyMarginEligibleSecurityItem struct {
	TradeDate string   `json:"trade_date"`
	TSCode    string   `json:"ts_code"`
	Name      string   `json:"name"`
	Exchange  Exchange `json:"exchange"`
}

// StockDailyMarginEligibleSecurityList is a list of margin_secs rows.
type StockDailyMarginEligibleSecurityList []*StockDailyMarginEligibleSecurityItem

// DailyMarginEligibleSecurity returns the securities eligible for the margin
// trading of the three exchanges, the ETFs included, the list is updated
// before the market opens every day.
//
// API: margin_secs, see https://tushare.pro/document/2?doc_id=326.
// The API requires 2000 points, 5000 points remove the limit on the total,
// and it returns at most 6000 rows per request. It documents no limit and
// offset, so the request is not paginated, and no frequency limit, so it
// falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyMarginEligibleSecurity(ctx context.Context, params *StockDailyMarginEligibleSecurityParams, opts ...*RequestOption) (StockDailyMarginEligibleSecurityList, error) {
	if params == nil {
		params = &StockDailyMarginEligibleSecurityParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockDailyMarginEligibleSecurityAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyMarginEligibleSecurityList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
