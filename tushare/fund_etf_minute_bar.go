package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the etf_mins response.
const (
	FundETFMinuteBarFieldTSCode    = "ts_code"
	FundETFMinuteBarFieldTradeTime = "trade_time"
	FundETFMinuteBarFieldOpen      = "open"
	FundETFMinuteBarFieldClose     = "close"
	FundETFMinuteBarFieldHigh      = "high"
	FundETFMinuteBarFieldLow       = "low"
	FundETFMinuteBarFieldVol       = "vol"
	FundETFMinuteBarFieldAmount    = "amount"
)

// Values accepted by the etf_mins API.
var (
	FundETFMinuteBarFields = []string{
		FundETFMinuteBarFieldTSCode,
		FundETFMinuteBarFieldTradeTime,
		FundETFMinuteBarFieldOpen,
		FundETFMinuteBarFieldClose,
		FundETFMinuteBarFieldHigh,
		FundETFMinuteBarFieldLow,
		FundETFMinuteBarFieldVol,
		FundETFMinuteBarFieldAmount,
	}
)

// FundETFMinuteBarAPIName is the name of the etf_mins API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FundETFMinuteBarAPIName = "etf_mins"

// FundETFMinuteBarParams holds the input parameters of the etf_mins API.
// TSCode and Freq are required.
type FundETFMinuteBarParams struct {
	// TSCode is the ETF code.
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
func (p *FundETFMinuteBarParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("etf_mins: ts_code is required")
	}
	if p.Freq == "" {
		return fmt.Errorf("etf_mins: freq is required")
	}
	if !slices.Contains(MinuteBarFreqs, p.Freq) {
		return fmt.Errorf("etf_mins: invalid freq %q", p.Freq)
	}
	if err := validateDateTime(FundETFMinuteBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDateTime(FundETFMinuteBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(FundETFMinuteBarFields, field) {
			return fmt.Errorf("etf_mins: unknown field %q", field)
		}
	}

	return nil
}

// FundETFMinuteBarItem is one row of the etf_mins response.
type FundETFMinuteBarItem struct {
	TSCode    string  `json:"ts_code"`
	TradeTime string  `json:"trade_time"`
	Open      float64 `json:"open"`
	Close     float64 `json:"close"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Vol       int     `json:"vol"`
	Amount    float64 `json:"amount"`
}

// FundETFMinuteBarList is a list of etf_mins rows.
type FundETFMinuteBarList []*FundETFMinuteBarItem

// ETFMinuteBar returns the historical minute bars of an ETF.
//
// API: etf_mins, see https://tushare.pro/document/2?doc_id=387.
// The API requires a separately granted permission and returns at most 8000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) ETFMinuteBar(ctx context.Context, params *FundETFMinuteBarParams, opts ...*RequestOption) (FundETFMinuteBarList, error) {
	if params == nil {
		params = &FundETFMinuteBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FundETFMinuteBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundETFMinuteBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
