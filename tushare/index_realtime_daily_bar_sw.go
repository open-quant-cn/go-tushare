package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the rt_sw_k response.
const (
	IndexRealtimeDailyBarSWFieldTSCode    = "ts_code"
	IndexRealtimeDailyBarSWFieldName      = "name"
	IndexRealtimeDailyBarSWFieldTradeTime = "trade_time"
	IndexRealtimeDailyBarSWFieldClose     = "close"
	IndexRealtimeDailyBarSWFieldPreClose  = "pre_close"
	IndexRealtimeDailyBarSWFieldHigh      = "high"
	IndexRealtimeDailyBarSWFieldOpen      = "open"
	IndexRealtimeDailyBarSWFieldLow       = "low"
	IndexRealtimeDailyBarSWFieldVol       = "vol"
	IndexRealtimeDailyBarSWFieldAmount    = "amount"
)

// Values accepted by the rt_sw_k API.
var (
	indexRealtimeDailyBarSWFields = []string{
		IndexRealtimeDailyBarSWFieldTSCode,
		IndexRealtimeDailyBarSWFieldName,
		IndexRealtimeDailyBarSWFieldTradeTime,
		IndexRealtimeDailyBarSWFieldClose,
		IndexRealtimeDailyBarSWFieldPreClose,
		IndexRealtimeDailyBarSWFieldHigh,
		IndexRealtimeDailyBarSWFieldOpen,
		IndexRealtimeDailyBarSWFieldLow,
		IndexRealtimeDailyBarSWFieldVol,
		IndexRealtimeDailyBarSWFieldAmount,
	}
)

// indexRealtimeDailyBarSWAPIName is the name of the rt_sw_k API, it also keys the
// rate limit declared by the API in apiRateLimits.
const indexRealtimeDailyBarSWAPIName = "rt_sw_k"

// IndexRealtimeDailyBarSWParams holds the input parameters of the rt_sw_k
// API. Every parameter is optional.
type IndexRealtimeDailyBarSWParams struct {
	// TSCode is one Shenwan index code or several codes separated by commas,
	// every index is returned when it is empty.
	TSCode string `json:"ts_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *IndexRealtimeDailyBarSWParams) validate() error {
	for _, field := range p.Fields {
		if !slices.Contains(indexRealtimeDailyBarSWFields, field) {
			return fmt.Errorf("rt_sw_k: unknown field %q", field)
		}
	}

	return nil
}

// IndexRealtimeDailyBarSWItem is one row of the rt_sw_k response.
type IndexRealtimeDailyBarSWItem struct {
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

// IndexRealtimeDailyBarSWList is a list of rt_sw_k rows.
type IndexRealtimeDailyBarSWList []*IndexRealtimeDailyBarSWItem

// RealtimeDailyBarSW returns the latest cross section of the Shenwan industry
// indices.
//
// API: rt_sw_k, see https://tushare.pro/document/2?doc_id=417.
// The API requires a separately granted permission and documents no row
// limit. It documents no limit and offset, so the request is not paginated.
// It documents no frequency limit, so it falls back to the base rate limit of
// the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *IndexAPI) RealtimeDailyBarSW(ctx context.Context, params *IndexRealtimeDailyBarSWParams, opts ...*RequestOption) (IndexRealtimeDailyBarSWList, error) {
	if params == nil {
		params = &IndexRealtimeDailyBarSWParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: indexRealtimeDailyBarSWAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(IndexRealtimeDailyBarSWList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
