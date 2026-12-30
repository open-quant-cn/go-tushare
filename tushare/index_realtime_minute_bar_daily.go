package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the rt_idx_min_daily response.
const (
	IndexRealtimeMinuteBarDailyFieldTSCode = "ts_code"
	IndexRealtimeMinuteBarDailyFieldTime   = "time"
	IndexRealtimeMinuteBarDailyFieldOpen   = "open"
	IndexRealtimeMinuteBarDailyFieldClose  = "close"
	IndexRealtimeMinuteBarDailyFieldHigh   = "high"
	IndexRealtimeMinuteBarDailyFieldLow    = "low"
	IndexRealtimeMinuteBarDailyFieldVol    = "vol"
	IndexRealtimeMinuteBarDailyFieldAmount = "amount"
)

// Values accepted by the rt_idx_min_daily API.
var (
	indexRealtimeMinuteBarDailyFields = []string{
		IndexRealtimeMinuteBarDailyFieldTSCode,
		IndexRealtimeMinuteBarDailyFieldTime,
		IndexRealtimeMinuteBarDailyFieldOpen,
		IndexRealtimeMinuteBarDailyFieldClose,
		IndexRealtimeMinuteBarDailyFieldHigh,
		IndexRealtimeMinuteBarDailyFieldLow,
		IndexRealtimeMinuteBarDailyFieldVol,
		IndexRealtimeMinuteBarDailyFieldAmount,
	}
)

// indexRealtimeMinuteBarDailyAPIName is the name of the rt_idx_min_daily API, it also keys the
// rate limit declared by the API in apiRateLimits.
const indexRealtimeMinuteBarDailyAPIName = "rt_idx_min_daily"

// IndexRealtimeMinuteBarDailyParams holds the input parameters of the
// rt_idx_min_daily API. Freq and TSCode are required.
type IndexRealtimeMinuteBarDailyParams struct {
	// Freq is the frequency of the bars.
	Freq RealtimeMinuteBarFreq `json:"freq,omitempty"`
	// TSCode is the index code, only a single code is supported.
	TSCode string `json:"ts_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *IndexRealtimeMinuteBarDailyParams) validate() error {
	if p.Freq == "" {
		return fmt.Errorf("rt_idx_min_daily: freq is required")
	}
	if !slices.Contains(realtimeMinuteBarFreqs, p.Freq) {
		return fmt.Errorf("rt_idx_min_daily: invalid freq %q", p.Freq)
	}
	if p.TSCode == "" {
		return fmt.Errorf("rt_idx_min_daily: ts_code is required")
	}
	for _, field := range p.Fields {
		if !slices.Contains(indexRealtimeMinuteBarDailyFields, field) {
			return fmt.Errorf("rt_idx_min_daily: unknown field %q", field)
		}
	}

	return nil
}

// IndexRealtimeMinuteBarDailyItem is one row of the rt_idx_min_daily response.
type IndexRealtimeMinuteBarDailyItem struct {
	TSCode string  `json:"ts_code"`
	Time   string  `json:"time"`
	Open   float64 `json:"open"`
	Close  float64 `json:"close"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Vol    float64 `json:"vol"`
	Amount float64 `json:"amount"`
}

// IndexRealtimeMinuteBarDailyList is a list of rt_idx_min_daily rows.
type IndexRealtimeMinuteBarDailyList []*IndexRealtimeMinuteBarDailyItem

// RealtimeMinuteBarDaily returns every minute bar of a single exchange index
// since the market opened.
//
// API: rt_idx_min_daily, see https://tushare.pro/document/2?doc_id=420.
// The API requires a separately granted permission and documents no row
// limit. It documents no limit and offset, so the request is not paginated.
// It documents no frequency limit, so it falls back to the base rate limit of
// the client.
//
// The API has no documentation page of its own, it is documented in the note
// of the rt_idx_min page and shares the permission of rt_idx_min.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *IndexAPI) RealtimeMinuteBarDaily(ctx context.Context, params *IndexRealtimeMinuteBarDailyParams, opts ...*RequestOption) (IndexRealtimeMinuteBarDailyList, error) {
	if params == nil {
		params = &IndexRealtimeMinuteBarDailyParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: indexRealtimeMinuteBarDailyAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(IndexRealtimeMinuteBarDailyList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
