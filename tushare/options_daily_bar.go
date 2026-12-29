package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the opt_daily response.
const (
	OptionDailyBarFieldTSCode    = "ts_code"
	OptionDailyBarFieldTradeDate = "trade_date"
	OptionDailyBarFieldExchange  = "exchange"
	OptionDailyBarFieldPreSettle = "pre_settle"
	OptionDailyBarFieldPreClose  = "pre_close"
	OptionDailyBarFieldOpen      = "open"
	OptionDailyBarFieldHigh      = "high"
	OptionDailyBarFieldLow       = "low"
	OptionDailyBarFieldClose     = "close"
	OptionDailyBarFieldSettle    = "settle"
	OptionDailyBarFieldVol       = "vol"
	OptionDailyBarFieldAmount    = "amount"
	OptionDailyBarFieldOI        = "oi"
)

// Values accepted by the opt_daily API.
var (
	optionDailyBarExchanges = []Exchange{ExchangeSSE, ExchangeSZSE, ExchangeCFFEX, ExchangeDCE, ExchangeSHFE, ExchangeCZCE}
	optionDailyBarFields    = []string{
		OptionDailyBarFieldTSCode,
		OptionDailyBarFieldTradeDate,
		OptionDailyBarFieldExchange,
		OptionDailyBarFieldPreSettle,
		OptionDailyBarFieldPreClose,
		OptionDailyBarFieldOpen,
		OptionDailyBarFieldHigh,
		OptionDailyBarFieldLow,
		OptionDailyBarFieldClose,
		OptionDailyBarFieldSettle,
		OptionDailyBarFieldVol,
		OptionDailyBarFieldAmount,
		OptionDailyBarFieldOI,
	}
)

// optionDailyBarAPIName is the name of the opt_daily API, it also keys the
// rate limit declared by the API in apiRateLimits.
const optionDailyBarAPIName = "opt_daily"

// OptionDailyBarParams holds the input parameters of the opt_daily API. One
// of TSCode, TradeDate, StartDate and EndDate is required.
type OptionDailyBarParams struct {
	// TSCode is the TS contract code.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Exchange is the exchange code of the contracts.
	Exchange Exchange `json:"exchange,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *OptionDailyBarParams) validate() error {
	if p.TSCode == "" && p.TradeDate == "" && p.StartDate == "" && p.EndDate == "" {
		return fmt.Errorf("opt_daily: ts_code, trade_date, start_date or end_date is required")
	}
	if err := validateDate(optionDailyBarAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(optionDailyBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(optionDailyBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if p.Exchange != "" && !slices.Contains(optionDailyBarExchanges, p.Exchange) {
		return fmt.Errorf("opt_daily: invalid exchange %q", p.Exchange)
	}
	for _, field := range p.Fields {
		if !slices.Contains(optionDailyBarFields, field) {
			return fmt.Errorf("opt_daily: unknown field %q", field)
		}
	}

	return nil
}

// OptionDailyBarItem is one row of the opt_daily response.
type OptionDailyBarItem struct {
	TSCode    string   `json:"ts_code"`
	TradeDate string   `json:"trade_date"`
	Exchange  Exchange `json:"exchange"`
	PreSettle float64  `json:"pre_settle"`
	PreClose  float64  `json:"pre_close"`
	Open      float64  `json:"open"`
	High      float64  `json:"high"`
	Low       float64  `json:"low"`
	Close     float64  `json:"close"`
	Settle    float64  `json:"settle"`
	Vol       float64  `json:"vol"`
	Amount    float64  `json:"amount"`
	OI        float64  `json:"oi"`
}

// OptionDailyBarList is a list of opt_daily rows.
type OptionDailyBarList []*OptionDailyBarItem

// OptionDailyBar returns the daily quotes of the option contracts.
//
// API: opt_daily, see https://tushare.pro/document/2?doc_id=159.
// The API requires 2000 points and returns at most 15000 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *OptionsAPI) OptionDailyBar(ctx context.Context, params *OptionDailyBarParams, opts ...*RequestOption) (OptionDailyBarList, error) {
	if params == nil {
		params = &OptionDailyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: optionDailyBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(OptionDailyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
