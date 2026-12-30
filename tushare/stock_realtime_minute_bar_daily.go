package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the rt_min_daily response.
const (
	StockRealtimeMinuteBarDailyFieldTSCode = "ts_code"
	StockRealtimeMinuteBarDailyFieldFreq   = "freq"
	StockRealtimeMinuteBarDailyFieldTime   = "time"
	StockRealtimeMinuteBarDailyFieldOpen   = "open"
	StockRealtimeMinuteBarDailyFieldClose  = "close"
	StockRealtimeMinuteBarDailyFieldHigh   = "high"
	StockRealtimeMinuteBarDailyFieldLow    = "low"
	StockRealtimeMinuteBarDailyFieldVol    = "vol"
	StockRealtimeMinuteBarDailyFieldAmount = "amount"
)

// Values accepted by the rt_min_daily API.
var (
	StockRealtimeMinuteBarDailyFields = []string{
		StockRealtimeMinuteBarDailyFieldTSCode,
		StockRealtimeMinuteBarDailyFieldFreq,
		StockRealtimeMinuteBarDailyFieldTime,
		StockRealtimeMinuteBarDailyFieldOpen,
		StockRealtimeMinuteBarDailyFieldClose,
		StockRealtimeMinuteBarDailyFieldHigh,
		StockRealtimeMinuteBarDailyFieldLow,
		StockRealtimeMinuteBarDailyFieldVol,
		StockRealtimeMinuteBarDailyFieldAmount,
	}
)

// StockRealtimeMinuteBarDailyAPIName is the name of the rt_min_daily API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockRealtimeMinuteBarDailyAPIName = "rt_min_daily"

// StockRealtimeMinuteBarDailyParams holds the input parameters of the
// rt_min_daily API. Freq and TSCode are required.
type StockRealtimeMinuteBarDailyParams struct {
	// Freq is the frequency of the bars.
	Freq RealtimeMinuteBarFreq `json:"freq,omitempty"`
	// TSCode is the TS stock code, only a single code is supported.
	TSCode string `json:"ts_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockRealtimeMinuteBarDailyParams) validate() error {
	if p.Freq == "" {
		return fmt.Errorf("rt_min_daily: freq is required")
	}
	if !slices.Contains(RealtimeMinuteBarFreqs, p.Freq) {
		return fmt.Errorf("rt_min_daily: invalid freq %q", p.Freq)
	}
	if p.TSCode == "" {
		return fmt.Errorf("rt_min_daily: ts_code is required")
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockRealtimeMinuteBarDailyFields, field) {
			return fmt.Errorf("rt_min_daily: unknown field %q", field)
		}
	}

	return nil
}

// StockRealtimeMinuteBarDailyItem is one row of the rt_min_daily response.
type StockRealtimeMinuteBarDailyItem struct {
	TSCode string  `json:"ts_code"`
	Freq   string  `json:"freq"`
	Time   string  `json:"time"`
	Open   float64 `json:"open"`
	Close  float64 `json:"close"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Vol    float64 `json:"vol"`
	Amount float64 `json:"amount"`
}

// StockRealtimeMinuteBarDailyList is a list of rt_min_daily rows.
type StockRealtimeMinuteBarDailyList []*StockRealtimeMinuteBarDailyItem

// RealtimeMinuteBarDaily returns every minute bar of a single A share since
// the market opened.
//
// API: rt_min_daily, see https://tushare.pro/document/2?doc_id=457.
// The API requires a separately granted permission and documents no row
// limit. It documents no limit and offset, so the request is not paginated.
// It documents no frequency limit, so it falls back to the base rate limit of
// the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) RealtimeMinuteBarDaily(ctx context.Context, params *StockRealtimeMinuteBarDailyParams, opts ...*RequestOption) (StockRealtimeMinuteBarDailyList, error) {
	if params == nil {
		params = &StockRealtimeMinuteBarDailyParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockRealtimeMinuteBarDailyAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockRealtimeMinuteBarDailyList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
