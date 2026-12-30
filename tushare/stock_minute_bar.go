package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the stk_mins response.
const (
	StockMinuteBarFieldTSCode    = "ts_code"
	StockMinuteBarFieldTradeTime = "trade_time"
	StockMinuteBarFieldOpen      = "open"
	StockMinuteBarFieldClose     = "close"
	StockMinuteBarFieldHigh      = "high"
	StockMinuteBarFieldLow       = "low"
	StockMinuteBarFieldVol       = "vol"
	StockMinuteBarFieldAmount    = "amount"
)

// Values accepted by the stk_mins API.
var (
	StockMinuteBarFields = []string{
		StockMinuteBarFieldTSCode,
		StockMinuteBarFieldTradeTime,
		StockMinuteBarFieldOpen,
		StockMinuteBarFieldClose,
		StockMinuteBarFieldHigh,
		StockMinuteBarFieldLow,
		StockMinuteBarFieldVol,
		StockMinuteBarFieldAmount,
	}
)

// StockMinuteBarAPIName is the name of the stk_mins API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockMinuteBarAPIName = "stk_mins"

// StockMinuteBarParams holds the input parameters of the stk_mins API. TSCode
// and Freq are required.
type StockMinuteBarParams struct {
	// TSCode is the TS stock code.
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
func (p *StockMinuteBarParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("stk_mins: ts_code is required")
	}
	if p.Freq == "" {
		return fmt.Errorf("stk_mins: freq is required")
	}
	if !slices.Contains(MinuteBarFreqs, p.Freq) {
		return fmt.Errorf("stk_mins: invalid freq %q", p.Freq)
	}
	if err := validateDateTime(StockMinuteBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDateTime(StockMinuteBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockMinuteBarFields, field) {
			return fmt.Errorf("stk_mins: unknown field %q", field)
		}
	}

	return nil
}

// StockMinuteBarItem is one row of the stk_mins response.
type StockMinuteBarItem struct {
	TSCode    string  `json:"ts_code"`
	TradeTime string  `json:"trade_time"`
	Open      float64 `json:"open"`
	Close     float64 `json:"close"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Vol       int     `json:"vol"`
	Amount    float64 `json:"amount"`
}

// StockMinuteBarList is a list of stk_mins rows.
type StockMinuteBarList []*StockMinuteBarItem

// MinuteBar returns the historical minute bars of an A share.
//
// API: stk_mins, see https://tushare.pro/document/2?doc_id=370.
// The API requires a separately granted permission and returns at most 8000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It allows 500 requests per minute and 300000 requests per day,
// declared in apiRateLimits.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) MinuteBar(ctx context.Context, params *StockMinuteBarParams, opts ...*RequestOption) (StockMinuteBarList, error) {
	if params == nil {
		params = &StockMinuteBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockMinuteBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockMinuteBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
