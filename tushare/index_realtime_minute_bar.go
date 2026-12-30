package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the rt_idx_min response.
const (
	IndexRealtimeMinuteBarFieldTSCode = "ts_code"
	IndexRealtimeMinuteBarFieldTime   = "time"
	IndexRealtimeMinuteBarFieldOpen   = "open"
	IndexRealtimeMinuteBarFieldClose  = "close"
	IndexRealtimeMinuteBarFieldHigh   = "high"
	IndexRealtimeMinuteBarFieldLow    = "low"
	IndexRealtimeMinuteBarFieldVol    = "vol"
	IndexRealtimeMinuteBarFieldAmount = "amount"
)

// Values accepted by the rt_idx_min API.
var (
	indexRealtimeMinuteBarFields = []string{
		IndexRealtimeMinuteBarFieldTSCode,
		IndexRealtimeMinuteBarFieldTime,
		IndexRealtimeMinuteBarFieldOpen,
		IndexRealtimeMinuteBarFieldClose,
		IndexRealtimeMinuteBarFieldHigh,
		IndexRealtimeMinuteBarFieldLow,
		IndexRealtimeMinuteBarFieldVol,
		IndexRealtimeMinuteBarFieldAmount,
	}
)

// indexRealtimeMinuteBarAPIName is the name of the rt_idx_min API, it also keys the
// rate limit declared by the API in apiRateLimits.
const indexRealtimeMinuteBarAPIName = "rt_idx_min"

// IndexRealtimeMinuteBarParams holds the input parameters of the rt_idx_min
// API. Freq and TSCode are required.
type IndexRealtimeMinuteBarParams struct {
	// Freq is the frequency of the bars.
	Freq RealtimeMinuteBarFreq `json:"freq,omitempty"`
	// TSCode is one index code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *IndexRealtimeMinuteBarParams) validate() error {
	if p.Freq == "" {
		return fmt.Errorf("rt_idx_min: freq is required")
	}
	if !slices.Contains(realtimeMinuteBarFreqs, p.Freq) {
		return fmt.Errorf("rt_idx_min: invalid freq %q", p.Freq)
	}
	if p.TSCode == "" {
		return fmt.Errorf("rt_idx_min: ts_code is required")
	}
	for _, field := range p.Fields {
		if !slices.Contains(indexRealtimeMinuteBarFields, field) {
			return fmt.Errorf("rt_idx_min: unknown field %q", field)
		}
	}

	return nil
}

// IndexRealtimeMinuteBarItem is one row of the rt_idx_min response.
type IndexRealtimeMinuteBarItem struct {
	TSCode string  `json:"ts_code"`
	Time   string  `json:"time"`
	Open   float64 `json:"open"`
	Close  float64 `json:"close"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Vol    float64 `json:"vol"`
	Amount float64 `json:"amount"`
}

// IndexRealtimeMinuteBarList is a list of rt_idx_min rows.
type IndexRealtimeMinuteBarList []*IndexRealtimeMinuteBarItem

// RealtimeMinuteBar returns the closed minute bars of the exchange indices of
// the current session.
//
// API: rt_idx_min, see https://tushare.pro/document/2?doc_id=420.
// The API requires a separately granted permission and returns at most 1000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *IndexAPI) RealtimeMinuteBar(ctx context.Context, params *IndexRealtimeMinuteBarParams, opts ...*RequestOption) (IndexRealtimeMinuteBarList, error) {
	if params == nil {
		params = &IndexRealtimeMinuteBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: indexRealtimeMinuteBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(IndexRealtimeMinuteBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
