package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the rt_min response.
const (
	StockRealtimeMinuteBarFieldTSCode = "ts_code"
	StockRealtimeMinuteBarFieldTime   = "time"
	StockRealtimeMinuteBarFieldOpen   = "open"
	StockRealtimeMinuteBarFieldClose  = "close"
	StockRealtimeMinuteBarFieldHigh   = "high"
	StockRealtimeMinuteBarFieldLow    = "low"
	StockRealtimeMinuteBarFieldVol    = "vol"
	StockRealtimeMinuteBarFieldAmount = "amount"
)

// Values accepted by the rt_min API.
var (
	StockRealtimeMinuteBarFields = []string{
		StockRealtimeMinuteBarFieldTSCode,
		StockRealtimeMinuteBarFieldTime,
		StockRealtimeMinuteBarFieldOpen,
		StockRealtimeMinuteBarFieldClose,
		StockRealtimeMinuteBarFieldHigh,
		StockRealtimeMinuteBarFieldLow,
		StockRealtimeMinuteBarFieldVol,
		StockRealtimeMinuteBarFieldAmount,
	}
)

// StockRealtimeMinuteBarAPIName is the name of the rt_min API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockRealtimeMinuteBarAPIName = "rt_min"

// StockRealtimeMinuteBarParams holds the input parameters of the rt_min API.
// Freq and TSCode are required.
type StockRealtimeMinuteBarParams struct {
	// Freq is the frequency of the bars.
	Freq RealtimeMinuteBarFreq `json:"freq,omitempty"`
	// TSCode is one TS stock code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockRealtimeMinuteBarParams) validate() error {
	if p.Freq == "" {
		return fmt.Errorf("rt_min: freq is required")
	}
	if !slices.Contains(RealtimeMinuteBarFreqs, p.Freq) {
		return fmt.Errorf("rt_min: invalid freq %q", p.Freq)
	}
	if p.TSCode == "" {
		return fmt.Errorf("rt_min: ts_code is required")
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockRealtimeMinuteBarFields, field) {
			return fmt.Errorf("rt_min: unknown field %q", field)
		}
	}

	return nil
}

// StockRealtimeMinuteBarItem is one row of the rt_min response.
type StockRealtimeMinuteBarItem struct {
	TSCode string  `json:"ts_code"`
	Time   string  `json:"time"`
	Open   float64 `json:"open"`
	Close  float64 `json:"close"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Vol    float64 `json:"vol"`
	Amount float64 `json:"amount"`
}

// StockRealtimeMinuteBarList is a list of rt_min rows.
type StockRealtimeMinuteBarList []*StockRealtimeMinuteBarItem

// RealtimeMinuteBar returns the closed minute bars of the A shares of the
// current session.
//
// API: rt_min, see https://tushare.pro/document/2?doc_id=374.
// The API requires a separately granted permission and returns at most 1000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) RealtimeMinuteBar(ctx context.Context, params *StockRealtimeMinuteBarParams, opts ...*RequestOption) (StockRealtimeMinuteBarList, error) {
	if params == nil {
		params = &StockRealtimeMinuteBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockRealtimeMinuteBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockRealtimeMinuteBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
