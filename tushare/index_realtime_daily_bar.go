package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the rt_idx_k response.
const (
	IndexRealtimeDailyBarFieldTSCode    = "ts_code"
	IndexRealtimeDailyBarFieldName      = "name"
	IndexRealtimeDailyBarFieldTradeTime = "trade_time"
	IndexRealtimeDailyBarFieldClose     = "close"
	IndexRealtimeDailyBarFieldPreClose  = "pre_close"
	IndexRealtimeDailyBarFieldHigh      = "high"
	IndexRealtimeDailyBarFieldOpen      = "open"
	IndexRealtimeDailyBarFieldLow       = "low"
	IndexRealtimeDailyBarFieldVol       = "vol"
	IndexRealtimeDailyBarFieldAmount    = "amount"
)

// Values accepted by the rt_idx_k API.
var (
	indexRealtimeDailyBarFields = []string{
		IndexRealtimeDailyBarFieldTSCode,
		IndexRealtimeDailyBarFieldName,
		IndexRealtimeDailyBarFieldTradeTime,
		IndexRealtimeDailyBarFieldClose,
		IndexRealtimeDailyBarFieldPreClose,
		IndexRealtimeDailyBarFieldHigh,
		IndexRealtimeDailyBarFieldOpen,
		IndexRealtimeDailyBarFieldLow,
		IndexRealtimeDailyBarFieldVol,
		IndexRealtimeDailyBarFieldAmount,
	}
)

// indexRealtimeDailyBarAPIName is the name of the rt_idx_k API, it also keys the
// rate limit declared by the API in apiRateLimits.
const indexRealtimeDailyBarAPIName = "rt_idx_k"

// IndexRealtimeDailyBarParams holds the input parameters of the rt_idx_k API.
// TSCode is required.
type IndexRealtimeDailyBarParams struct {
	// TSCode is one index code, several codes separated by commas or a wildcard,
	// for example 0*.SH.
	TSCode string `json:"ts_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *IndexRealtimeDailyBarParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("rt_idx_k: ts_code is required")
	}
	for _, field := range p.Fields {
		if !slices.Contains(indexRealtimeDailyBarFields, field) {
			return fmt.Errorf("rt_idx_k: unknown field %q", field)
		}
	}

	return nil
}

// IndexRealtimeDailyBarItem is one row of the rt_idx_k response.
type IndexRealtimeDailyBarItem struct {
	TSCode    string  `json:"ts_code"`
	Name      string  `json:"name"`
	TradeTime string  `json:"trade_time"`
	Close     float64 `json:"close"`
	PreClose  float64 `json:"pre_close"`
	High      float64 `json:"high"`
	Open      float64 `json:"open"`
	Low       float64 `json:"low"`
	Vol       float64 `json:"vol"`
	Amount    float64 `json:"amount"`
}

// IndexRealtimeDailyBarList is a list of rt_idx_k rows.
type IndexRealtimeDailyBarList []*IndexRealtimeDailyBarItem

// RealtimeDailyBar returns the realtime daily bar of the exchange indices
// since the market opened.
//
// API: rt_idx_k, see https://tushare.pro/document/2?doc_id=403.
// The API requires a separately granted permission and documents no row
// limit. It documents no limit and offset, so the request is not paginated.
// It documents no frequency limit, so it falls back to the base rate limit of
// the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *IndexAPI) RealtimeDailyBar(ctx context.Context, params *IndexRealtimeDailyBarParams, opts ...*RequestOption) (IndexRealtimeDailyBarList, error) {
	if params == nil {
		params = &IndexRealtimeDailyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: indexRealtimeDailyBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(IndexRealtimeDailyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
