package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the sw_mins response.
const (
	IndexMinuteBarSWFieldTSCode    = "ts_code"
	IndexMinuteBarSWFieldTradeTime = "trade_time"
	IndexMinuteBarSWFieldOpen      = "open"
	IndexMinuteBarSWFieldClose     = "close"
	IndexMinuteBarSWFieldHigh      = "high"
	IndexMinuteBarSWFieldLow       = "low"
	IndexMinuteBarSWFieldAmount    = "amount"
	IndexMinuteBarSWFieldVol       = "vol"
)

// Values accepted by the sw_mins API.
var (
	IndexMinuteBarSWFields = []string{
		IndexMinuteBarSWFieldTSCode,
		IndexMinuteBarSWFieldTradeTime,
		IndexMinuteBarSWFieldOpen,
		IndexMinuteBarSWFieldClose,
		IndexMinuteBarSWFieldHigh,
		IndexMinuteBarSWFieldLow,
		IndexMinuteBarSWFieldAmount,
		IndexMinuteBarSWFieldVol,
	}
)

// IndexMinuteBarSWAPIName is the name of the sw_mins API, it also keys the
// rate limit declared by the API in apiRateLimits.
const IndexMinuteBarSWAPIName = "sw_mins"

// IndexMinuteBarSWParams holds the input parameters of the sw_mins API.
// TSCode and Freq are required.
type IndexMinuteBarSWParams struct {
	// TSCode is the Shenwan index code.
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
func (p *IndexMinuteBarSWParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("sw_mins: ts_code is required")
	}
	if p.Freq == "" {
		return fmt.Errorf("sw_mins: freq is required")
	}
	if !slices.Contains(MinuteBarFreqs, p.Freq) {
		return fmt.Errorf("sw_mins: invalid freq %q", p.Freq)
	}
	if err := validateDateTime(IndexMinuteBarSWAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDateTime(IndexMinuteBarSWAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(IndexMinuteBarSWFields, field) {
			return fmt.Errorf("sw_mins: unknown field %q", field)
		}
	}

	return nil
}

// IndexMinuteBarSWItem is one row of the sw_mins response.
type IndexMinuteBarSWItem struct {
	TSCode    string  `json:"ts_code"`
	TradeTime string  `json:"trade_time"`
	Open      float64 `json:"open"`
	Close     float64 `json:"close"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Amount    float64 `json:"amount"`
	Vol       float64 `json:"vol"`
}

// IndexMinuteBarSWList is a list of sw_mins rows.
type IndexMinuteBarSWList []*IndexMinuteBarSWItem

// MinuteBarSW returns the historical minute bars of a Shenwan index.
//
// API: sw_mins, see https://tushare.pro/document/2?doc_id=469.
// The API requires a separately granted permission and returns at most 5000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *IndexAPI) MinuteBarSW(ctx context.Context, params *IndexMinuteBarSWParams, opts ...*RequestOption) (IndexMinuteBarSWList, error) {
	if params == nil {
		params = &IndexMinuteBarSWParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: IndexMinuteBarSWAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(IndexMinuteBarSWList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
