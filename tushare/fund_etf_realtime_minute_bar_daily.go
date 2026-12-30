package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the rt_etf_min_daily response.
const (
	FundETFRealtimeMinuteBarDailyFieldTSCode = "ts_code"
	FundETFRealtimeMinuteBarDailyFieldTime   = "time"
	FundETFRealtimeMinuteBarDailyFieldOpen   = "open"
	FundETFRealtimeMinuteBarDailyFieldClose  = "close"
	FundETFRealtimeMinuteBarDailyFieldHigh   = "high"
	FundETFRealtimeMinuteBarDailyFieldLow    = "low"
	FundETFRealtimeMinuteBarDailyFieldVol    = "vol"
	FundETFRealtimeMinuteBarDailyFieldAmount = "amount"
)

// Values accepted by the rt_etf_min_daily API.
var (
	FundETFRealtimeMinuteBarDailyFields = []string{
		FundETFRealtimeMinuteBarDailyFieldTSCode,
		FundETFRealtimeMinuteBarDailyFieldTime,
		FundETFRealtimeMinuteBarDailyFieldOpen,
		FundETFRealtimeMinuteBarDailyFieldClose,
		FundETFRealtimeMinuteBarDailyFieldHigh,
		FundETFRealtimeMinuteBarDailyFieldLow,
		FundETFRealtimeMinuteBarDailyFieldVol,
		FundETFRealtimeMinuteBarDailyFieldAmount,
	}
)

// FundETFRealtimeMinuteBarDailyAPIName is the name of the rt_etf_min_daily API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FundETFRealtimeMinuteBarDailyAPIName = "rt_etf_min_daily"

// FundETFRealtimeMinuteBarDailyParams holds the input parameters of the
// rt_etf_min_daily API. Freq and TSCode are required.
type FundETFRealtimeMinuteBarDailyParams struct {
	// Freq is the frequency of the bars.
	Freq RealtimeMinuteBarFreq `json:"freq,omitempty"`
	// TSCode is the ETF code, only a single code is supported.
	TSCode string `json:"ts_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FundETFRealtimeMinuteBarDailyParams) validate() error {
	if p.Freq == "" {
		return fmt.Errorf("rt_etf_min_daily: freq is required")
	}
	if !slices.Contains(RealtimeMinuteBarFreqs, p.Freq) {
		return fmt.Errorf("rt_etf_min_daily: invalid freq %q", p.Freq)
	}
	if p.TSCode == "" {
		return fmt.Errorf("rt_etf_min_daily: ts_code is required")
	}
	for _, field := range p.Fields {
		if !slices.Contains(FundETFRealtimeMinuteBarDailyFields, field) {
			return fmt.Errorf("rt_etf_min_daily: unknown field %q", field)
		}
	}

	return nil
}

// FundETFRealtimeMinuteBarDailyItem is one row of the rt_etf_min_daily response.
type FundETFRealtimeMinuteBarDailyItem struct {
	TSCode string  `json:"ts_code"`
	Time   string  `json:"time"`
	Open   float64 `json:"open"`
	Close  float64 `json:"close"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Vol    float64 `json:"vol"`
	Amount float64 `json:"amount"`
}

// FundETFRealtimeMinuteBarDailyList is a list of rt_etf_min_daily rows.
type FundETFRealtimeMinuteBarDailyList []*FundETFRealtimeMinuteBarDailyItem

// ETFRealtimeMinuteBarDaily returns every minute bar of a single ETF since
// the market opened.
//
// API: rt_etf_min_daily, see https://tushare.pro/document/2?doc_id=470.
// The API requires a separately granted permission and returns at most 1000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) ETFRealtimeMinuteBarDaily(ctx context.Context, params *FundETFRealtimeMinuteBarDailyParams, opts ...*RequestOption) (FundETFRealtimeMinuteBarDailyList, error) {
	if params == nil {
		params = &FundETFRealtimeMinuteBarDailyParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FundETFRealtimeMinuteBarDailyAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundETFRealtimeMinuteBarDailyList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
