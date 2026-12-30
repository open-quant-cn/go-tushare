package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the rt_hk_k response.
const (
	HKRealtimeDailyBarFieldTSCode   = "ts_code"
	HKRealtimeDailyBarFieldPreClose = "pre_close"
	HKRealtimeDailyBarFieldClose    = "close"
	HKRealtimeDailyBarFieldHigh     = "high"
	HKRealtimeDailyBarFieldOpen     = "open"
	HKRealtimeDailyBarFieldLow      = "low"
	HKRealtimeDailyBarFieldVol      = "vol"
	HKRealtimeDailyBarFieldAmount   = "amount"
)

// Values accepted by the rt_hk_k API.
var (
	HkRealtimeDailyBarFields = []string{
		HKRealtimeDailyBarFieldTSCode,
		HKRealtimeDailyBarFieldPreClose,
		HKRealtimeDailyBarFieldClose,
		HKRealtimeDailyBarFieldHigh,
		HKRealtimeDailyBarFieldOpen,
		HKRealtimeDailyBarFieldLow,
		HKRealtimeDailyBarFieldVol,
		HKRealtimeDailyBarFieldAmount,
	}
)

// HkRealtimeDailyBarAPIName is the name of the rt_hk_k API, it also keys the
// rate limit declared by the API in apiRateLimits.
const HkRealtimeDailyBarAPIName = "rt_hk_k"

// HKRealtimeDailyBarParams holds the input parameters of the rt_hk_k API.
// TSCode is required.
type HKRealtimeDailyBarParams struct {
	// TSCode is one TS code of a Hong Kong stock, several codes separated by
	// commas or a wildcard, for example 02*.HK.
	TSCode string `json:"ts_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *HKRealtimeDailyBarParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("rt_hk_k: ts_code is required")
	}
	for _, field := range p.Fields {
		if !slices.Contains(HkRealtimeDailyBarFields, field) {
			return fmt.Errorf("rt_hk_k: unknown field %q", field)
		}
	}

	return nil
}

// HKRealtimeDailyBarItem is one row of the rt_hk_k response.
type HKRealtimeDailyBarItem struct {
	TSCode   string  `json:"ts_code"`
	PreClose float64 `json:"pre_close"`
	Close    float64 `json:"close"`
	High     float64 `json:"high"`
	Open     float64 `json:"open"`
	Low      float64 `json:"low"`
	Vol      float64 `json:"vol"`
	Amount   float64 `json:"amount"`
}

// HKRealtimeDailyBarList is a list of rt_hk_k rows.
type HKRealtimeDailyBarList []*HKRealtimeDailyBarItem

// HKRealtimeDailyBar returns the realtime daily bar of the Hong Kong stocks.
//
// API: rt_hk_k, see https://tushare.pro/document/2?doc_id=383.
// The API requires a separately granted permission and returns at most 5000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) HKRealtimeDailyBar(ctx context.Context, params *HKRealtimeDailyBarParams, opts ...*RequestOption) (HKRealtimeDailyBarList, error) {
	if params == nil {
		params = &HKRealtimeDailyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: HkRealtimeDailyBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(HKRealtimeDailyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
