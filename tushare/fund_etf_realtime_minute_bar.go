package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the rt_etf_min response.
const (
	FundETFRealtimeMinuteBarFieldTSCode = "ts_code"
	FundETFRealtimeMinuteBarFieldTime   = "time"
	FundETFRealtimeMinuteBarFieldOpen   = "open"
	FundETFRealtimeMinuteBarFieldClose  = "close"
	FundETFRealtimeMinuteBarFieldHigh   = "high"
	FundETFRealtimeMinuteBarFieldLow    = "low"
	FundETFRealtimeMinuteBarFieldVol    = "vol"
	FundETFRealtimeMinuteBarFieldAmount = "amount"
)

// Values accepted by the rt_etf_min API.
var (
	fundETFRealtimeMinuteBarFields = []string{
		FundETFRealtimeMinuteBarFieldTSCode,
		FundETFRealtimeMinuteBarFieldTime,
		FundETFRealtimeMinuteBarFieldOpen,
		FundETFRealtimeMinuteBarFieldClose,
		FundETFRealtimeMinuteBarFieldHigh,
		FundETFRealtimeMinuteBarFieldLow,
		FundETFRealtimeMinuteBarFieldVol,
		FundETFRealtimeMinuteBarFieldAmount,
	}
)

// fundETFRealtimeMinuteBarAPIName is the name of the rt_etf_min API, it also keys the
// rate limit declared by the API in apiRateLimits.
const fundETFRealtimeMinuteBarAPIName = "rt_etf_min"

// FundETFRealtimeMinuteBarParams holds the input parameters of the rt_etf_min
// API. Freq and TSCode are required.
type FundETFRealtimeMinuteBarParams struct {
	// Freq is the frequency of the bars.
	Freq RealtimeMinuteBarFreq `json:"freq,omitempty"`
	// TSCode is one ETF code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FundETFRealtimeMinuteBarParams) validate() error {
	if p.Freq == "" {
		return fmt.Errorf("rt_etf_min: freq is required")
	}
	if !slices.Contains(realtimeMinuteBarFreqs, p.Freq) {
		return fmt.Errorf("rt_etf_min: invalid freq %q", p.Freq)
	}
	if p.TSCode == "" {
		return fmt.Errorf("rt_etf_min: ts_code is required")
	}
	for _, field := range p.Fields {
		if !slices.Contains(fundETFRealtimeMinuteBarFields, field) {
			return fmt.Errorf("rt_etf_min: unknown field %q", field)
		}
	}

	return nil
}

// FundETFRealtimeMinuteBarItem is one row of the rt_etf_min response.
type FundETFRealtimeMinuteBarItem struct {
	TSCode string  `json:"ts_code"`
	Time   string  `json:"time"`
	Open   float64 `json:"open"`
	Close  float64 `json:"close"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Vol    float64 `json:"vol"`
	Amount float64 `json:"amount"`
}

// FundETFRealtimeMinuteBarList is a list of rt_etf_min rows.
type FundETFRealtimeMinuteBarList []*FundETFRealtimeMinuteBarItem

// ETFRealtimeMinuteBar returns the closed minute bars of the ETFs of the
// current session.
//
// API: rt_etf_min, see https://tushare.pro/document/2?doc_id=416.
// The API requires a separately granted permission and returns at most 1000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) ETFRealtimeMinuteBar(ctx context.Context, params *FundETFRealtimeMinuteBarParams, opts ...*RequestOption) (FundETFRealtimeMinuteBarList, error) {
	if params == nil {
		params = &FundETFRealtimeMinuteBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: fundETFRealtimeMinuteBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundETFRealtimeMinuteBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
