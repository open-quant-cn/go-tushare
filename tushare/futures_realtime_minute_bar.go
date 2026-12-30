package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the rt_fut_min response.
const (
	FuturesRealtimeMinuteBarFieldCode   = "code"
	FuturesRealtimeMinuteBarFieldFreq   = "freq"
	FuturesRealtimeMinuteBarFieldTime   = "time"
	FuturesRealtimeMinuteBarFieldOpen   = "open"
	FuturesRealtimeMinuteBarFieldClose  = "close"
	FuturesRealtimeMinuteBarFieldHigh   = "high"
	FuturesRealtimeMinuteBarFieldLow    = "low"
	FuturesRealtimeMinuteBarFieldVol    = "vol"
	FuturesRealtimeMinuteBarFieldAmount = "amount"
	FuturesRealtimeMinuteBarFieldOI     = "oi"
)

// Values accepted by the rt_fut_min API.
var (
	futuresRealtimeMinuteBarFields = []string{
		FuturesRealtimeMinuteBarFieldCode,
		FuturesRealtimeMinuteBarFieldFreq,
		FuturesRealtimeMinuteBarFieldTime,
		FuturesRealtimeMinuteBarFieldOpen,
		FuturesRealtimeMinuteBarFieldClose,
		FuturesRealtimeMinuteBarFieldHigh,
		FuturesRealtimeMinuteBarFieldLow,
		FuturesRealtimeMinuteBarFieldVol,
		FuturesRealtimeMinuteBarFieldAmount,
		FuturesRealtimeMinuteBarFieldOI,
	}
)

// futuresRealtimeMinuteBarAPIName is the name of the rt_fut_min API, it also keys the
// rate limit declared by the API in apiRateLimits.
const futuresRealtimeMinuteBarAPIName = "rt_fut_min"

// FuturesRealtimeMinuteBarParams holds the input parameters of the rt_fut_min
// API. TSCode and Freq are required.
type FuturesRealtimeMinuteBarParams struct {
	// TSCode is one futures contract code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// Freq is the frequency of the bars.
	Freq RealtimeMinuteBarFreq `json:"freq,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FuturesRealtimeMinuteBarParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("rt_fut_min: ts_code is required")
	}
	if p.Freq == "" {
		return fmt.Errorf("rt_fut_min: freq is required")
	}
	if !slices.Contains(realtimeMinuteBarFreqs, p.Freq) {
		return fmt.Errorf("rt_fut_min: invalid freq %q", p.Freq)
	}
	for _, field := range p.Fields {
		if !slices.Contains(futuresRealtimeMinuteBarFields, field) {
			return fmt.Errorf("rt_fut_min: unknown field %q", field)
		}
	}

	return nil
}

// FuturesRealtimeMinuteBarItem is one row of the rt_fut_min response.
type FuturesRealtimeMinuteBarItem struct {
	Code   string  `json:"code"`
	Freq   string  `json:"freq"`
	Time   string  `json:"time"`
	Open   float64 `json:"open"`
	Close  float64 `json:"close"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Vol    int     `json:"vol"`
	Amount float64 `json:"amount"`
	OI     float64 `json:"oi"`
}

// FuturesRealtimeMinuteBarList is a list of rt_fut_min rows.
type FuturesRealtimeMinuteBarList []*FuturesRealtimeMinuteBarItem

// FuturesRealtimeMinuteBar returns the realtime minute bars of the futures
// contracts.
//
// API: rt_fut_min, see https://tushare.pro/document/2?doc_id=340.
// The API requires a separately granted permission and documents no row
// limit. It documents no limit and offset, so the request is not paginated.
// It allows 500 requests per minute, declared in apiRateLimits.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FuturesAPI) FuturesRealtimeMinuteBar(ctx context.Context, params *FuturesRealtimeMinuteBarParams, opts ...*RequestOption) (FuturesRealtimeMinuteBarList, error) {
	if params == nil {
		params = &FuturesRealtimeMinuteBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: futuresRealtimeMinuteBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FuturesRealtimeMinuteBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
