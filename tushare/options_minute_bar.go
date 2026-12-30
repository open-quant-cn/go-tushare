package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the opt_mins response.
const (
	OptionMinuteBarFieldTSCode    = "ts_code"
	OptionMinuteBarFieldTradeTime = "trade_time"
	OptionMinuteBarFieldOpen      = "open"
	OptionMinuteBarFieldClose     = "close"
	OptionMinuteBarFieldHigh      = "high"
	OptionMinuteBarFieldLow       = "low"
	OptionMinuteBarFieldVol       = "vol"
	OptionMinuteBarFieldAmount    = "amount"
	OptionMinuteBarFieldOI        = "oi"
)

// Values accepted by the opt_mins API.
var (
	optionMinuteBarFields = []string{
		OptionMinuteBarFieldTSCode,
		OptionMinuteBarFieldTradeTime,
		OptionMinuteBarFieldOpen,
		OptionMinuteBarFieldClose,
		OptionMinuteBarFieldHigh,
		OptionMinuteBarFieldLow,
		OptionMinuteBarFieldVol,
		OptionMinuteBarFieldAmount,
		OptionMinuteBarFieldOI,
	}
)

// optionMinuteBarAPIName is the name of the opt_mins API, it also keys the
// rate limit declared by the API in apiRateLimits.
const optionMinuteBarAPIName = "opt_mins"

// OptionMinuteBarParams holds the input parameters of the opt_mins API.
// TSCode and Freq are required.
type OptionMinuteBarParams struct {
	// TSCode is the option contract code.
	TSCode string `json:"ts_code,omitempty"`
	// Freq is the frequency of the bars.
	Freq MinuteBarFreq `json:"freq,omitempty"`
	// StartDate is the first moment of the range, formatted as YYYY-MM-DD
	// HH:MM:SS.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last moment of the range, formatted as YYYY-MM-DD HH:MM:SS.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *OptionMinuteBarParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("opt_mins: ts_code is required")
	}
	if p.Freq == "" {
		return fmt.Errorf("opt_mins: freq is required")
	}
	if !slices.Contains(minuteBarFreqs, p.Freq) {
		return fmt.Errorf("opt_mins: invalid freq %q", p.Freq)
	}
	if err := validateDateTime(optionMinuteBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDateTime(optionMinuteBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(optionMinuteBarFields, field) {
			return fmt.Errorf("opt_mins: unknown field %q", field)
		}
	}

	return nil
}

// OptionMinuteBarItem is one row of the opt_mins response.
type OptionMinuteBarItem struct {
	TSCode    string  `json:"ts_code"`
	TradeTime string  `json:"trade_time"`
	Open      float64 `json:"open"`
	Close     float64 `json:"close"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Vol       int     `json:"vol"`
	Amount    float64 `json:"amount"`
	OI        float64 `json:"oi"`
}

// OptionMinuteBarList is a list of opt_mins rows.
type OptionMinuteBarList []*OptionMinuteBarItem

// OptionMinuteBar returns the historical minute bars of an option contract.
//
// API: opt_mins, see https://tushare.pro/document/2?doc_id=341.
// The API requires a separately granted permission and returns at most 8000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *OptionsAPI) OptionMinuteBar(ctx context.Context, params *OptionMinuteBarParams, opts ...*RequestOption) (OptionMinuteBarList, error) {
	if params == nil {
		params = &OptionMinuteBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: optionMinuteBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(OptionMinuteBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
