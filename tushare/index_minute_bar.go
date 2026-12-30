package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the idx_mins response.
const (
	IndexMinuteBarFieldTSCode    = "ts_code"
	IndexMinuteBarFieldTradeTime = "trade_time"
	IndexMinuteBarFieldOpen      = "open"
	IndexMinuteBarFieldClose     = "close"
	IndexMinuteBarFieldHigh      = "high"
	IndexMinuteBarFieldLow       = "low"
	IndexMinuteBarFieldVol       = "vol"
	IndexMinuteBarFieldAmount    = "amount"
)

// Values accepted by the idx_mins API.
var (
	indexMinuteBarFields = []string{
		IndexMinuteBarFieldTSCode,
		IndexMinuteBarFieldTradeTime,
		IndexMinuteBarFieldOpen,
		IndexMinuteBarFieldClose,
		IndexMinuteBarFieldHigh,
		IndexMinuteBarFieldLow,
		IndexMinuteBarFieldVol,
		IndexMinuteBarFieldAmount,
	}
)

// indexMinuteBarAPIName is the name of the idx_mins API, it also keys the
// rate limit declared by the API in apiRateLimits.
const indexMinuteBarAPIName = "idx_mins"

// IndexMinuteBarParams holds the input parameters of the idx_mins API. TSCode
// and Freq are required.
type IndexMinuteBarParams struct {
	// TSCode is the index code.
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
func (p *IndexMinuteBarParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("idx_mins: ts_code is required")
	}
	if p.Freq == "" {
		return fmt.Errorf("idx_mins: freq is required")
	}
	if !slices.Contains(minuteBarFreqs, p.Freq) {
		return fmt.Errorf("idx_mins: invalid freq %q", p.Freq)
	}
	if err := validateDateTime(indexMinuteBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDateTime(indexMinuteBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(indexMinuteBarFields, field) {
			return fmt.Errorf("idx_mins: unknown field %q", field)
		}
	}

	return nil
}

// IndexMinuteBarItem is one row of the idx_mins response.
type IndexMinuteBarItem struct {
	TSCode    string  `json:"ts_code"`
	TradeTime string  `json:"trade_time"`
	Open      float64 `json:"open"`
	Close     float64 `json:"close"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Vol       int     `json:"vol"`
	Amount    float64 `json:"amount"`
}

// IndexMinuteBarList is a list of idx_mins rows.
type IndexMinuteBarList []*IndexMinuteBarItem

// MinuteBar returns the historical minute bars of an exchange index.
//
// API: idx_mins, see https://tushare.pro/document/2?doc_id=419.
// The API requires a separately granted permission and returns at most 8000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *IndexAPI) MinuteBar(ctx context.Context, params *IndexMinuteBarParams, opts ...*RequestOption) (IndexMinuteBarList, error) {
	if params == nil {
		params = &IndexMinuteBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: indexMinuteBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(IndexMinuteBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
