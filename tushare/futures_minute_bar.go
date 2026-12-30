package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the ft_mins response.
const (
	FuturesMinuteBarFieldTSCode    = "ts_code"
	FuturesMinuteBarFieldTradeTime = "trade_time"
	FuturesMinuteBarFieldOpen      = "open"
	FuturesMinuteBarFieldClose     = "close"
	FuturesMinuteBarFieldHigh      = "high"
	FuturesMinuteBarFieldLow       = "low"
	FuturesMinuteBarFieldVol       = "vol"
	FuturesMinuteBarFieldAmount    = "amount"
	FuturesMinuteBarFieldOI        = "oi"
)

// Values accepted by the ft_mins API.
var (
	FuturesMinuteBarFields = []string{
		FuturesMinuteBarFieldTSCode,
		FuturesMinuteBarFieldTradeTime,
		FuturesMinuteBarFieldOpen,
		FuturesMinuteBarFieldClose,
		FuturesMinuteBarFieldHigh,
		FuturesMinuteBarFieldLow,
		FuturesMinuteBarFieldVol,
		FuturesMinuteBarFieldAmount,
		FuturesMinuteBarFieldOI,
	}
)

// FuturesMinuteBarAPIName is the name of the ft_mins API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FuturesMinuteBarAPIName = "ft_mins"

// FuturesMinuteBarParams holds the input parameters of the ft_mins API.
// TSCode and Freq are required.
type FuturesMinuteBarParams struct {
	// TSCode is the futures contract code.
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
func (p *FuturesMinuteBarParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("ft_mins: ts_code is required")
	}
	if p.Freq == "" {
		return fmt.Errorf("ft_mins: freq is required")
	}
	if !slices.Contains(MinuteBarFreqs, p.Freq) {
		return fmt.Errorf("ft_mins: invalid freq %q", p.Freq)
	}
	if err := validateDateTime(FuturesMinuteBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDateTime(FuturesMinuteBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(FuturesMinuteBarFields, field) {
			return fmt.Errorf("ft_mins: unknown field %q", field)
		}
	}

	return nil
}

// FuturesMinuteBarItem is one row of the ft_mins response.
type FuturesMinuteBarItem struct {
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

// FuturesMinuteBarList is a list of ft_mins rows.
type FuturesMinuteBarList []*FuturesMinuteBarItem

// FuturesMinuteBar returns the historical minute bars of a futures contract.
//
// API: ft_mins, see https://tushare.pro/document/2?doc_id=313.
// The API requires a separately granted permission and returns at most 8000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The volume of the commodity futures is counted on one side since the first
// trading day of 2020.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FuturesAPI) FuturesMinuteBar(ctx context.Context, params *FuturesMinuteBarParams, opts ...*RequestOption) (FuturesMinuteBarList, error) {
	if params == nil {
		params = &FuturesMinuteBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FuturesMinuteBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FuturesMinuteBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
