package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the rt_cb_k response.
const (
	ConvertibleBondRealtimeDailyBarFieldTSCode     = "ts_code"
	ConvertibleBondRealtimeDailyBarFieldName       = "name"
	ConvertibleBondRealtimeDailyBarFieldPreClose   = "pre_close"
	ConvertibleBondRealtimeDailyBarFieldHigh       = "high"
	ConvertibleBondRealtimeDailyBarFieldOpen       = "open"
	ConvertibleBondRealtimeDailyBarFieldLow        = "low"
	ConvertibleBondRealtimeDailyBarFieldClose      = "close"
	ConvertibleBondRealtimeDailyBarFieldVol        = "vol"
	ConvertibleBondRealtimeDailyBarFieldAmount     = "amount"
	ConvertibleBondRealtimeDailyBarFieldNum        = "num"
	ConvertibleBondRealtimeDailyBarFieldAskPrice1  = "ask_price1"
	ConvertibleBondRealtimeDailyBarFieldAskVolume1 = "ask_volume1"
	ConvertibleBondRealtimeDailyBarFieldBidPrice1  = "bid_price1"
	ConvertibleBondRealtimeDailyBarFieldBidVolume1 = "bid_volume1"
	ConvertibleBondRealtimeDailyBarFieldTradeTime  = "trade_time"
)

// Values accepted by the rt_cb_k API.
var (
	convertibleBondRealtimeDailyBarFields = []string{
		ConvertibleBondRealtimeDailyBarFieldTSCode,
		ConvertibleBondRealtimeDailyBarFieldName,
		ConvertibleBondRealtimeDailyBarFieldPreClose,
		ConvertibleBondRealtimeDailyBarFieldHigh,
		ConvertibleBondRealtimeDailyBarFieldOpen,
		ConvertibleBondRealtimeDailyBarFieldLow,
		ConvertibleBondRealtimeDailyBarFieldClose,
		ConvertibleBondRealtimeDailyBarFieldVol,
		ConvertibleBondRealtimeDailyBarFieldAmount,
		ConvertibleBondRealtimeDailyBarFieldNum,
		ConvertibleBondRealtimeDailyBarFieldAskPrice1,
		ConvertibleBondRealtimeDailyBarFieldAskVolume1,
		ConvertibleBondRealtimeDailyBarFieldBidPrice1,
		ConvertibleBondRealtimeDailyBarFieldBidVolume1,
		ConvertibleBondRealtimeDailyBarFieldTradeTime,
	}
)

// convertibleBondRealtimeDailyBarAPIName is the name of the rt_cb_k API, it also keys the
// rate limit declared by the API in apiRateLimits.
const convertibleBondRealtimeDailyBarAPIName = "rt_cb_k"

// ConvertibleBondRealtimeDailyBarParams holds the input parameters of the
// rt_cb_k API. TSCode is required.
type ConvertibleBondRealtimeDailyBarParams struct {
	// TSCode is one convertible bond code, several codes separated by commas or a
	// wildcard, for example 11*.SH.
	TSCode string `json:"ts_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *ConvertibleBondRealtimeDailyBarParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("rt_cb_k: ts_code is required")
	}
	for _, field := range p.Fields {
		if !slices.Contains(convertibleBondRealtimeDailyBarFields, field) {
			return fmt.Errorf("rt_cb_k: unknown field %q", field)
		}
	}

	return nil
}

// ConvertibleBondRealtimeDailyBarItem is one row of the rt_cb_k response.
type ConvertibleBondRealtimeDailyBarItem struct {
	TSCode     string  `json:"ts_code"`
	Name       string  `json:"name"`
	PreClose   float64 `json:"pre_close"`
	High       float64 `json:"high"`
	Open       float64 `json:"open"`
	Low        float64 `json:"low"`
	Close      float64 `json:"close"`
	Vol        int     `json:"vol"`
	Amount     int     `json:"amount"`
	Num        int     `json:"num"`
	AskPrice1  float64 `json:"ask_price1"`
	AskVolume1 int     `json:"ask_volume1"`
	BidPrice1  float64 `json:"bid_price1"`
	BidVolume1 int     `json:"bid_volume1"`
	TradeTime  string  `json:"trade_time"`
}

// ConvertibleBondRealtimeDailyBarList is a list of rt_cb_k rows.
type ConvertibleBondRealtimeDailyBarList []*ConvertibleBondRealtimeDailyBarItem

// ConvertibleBondRealtimeDailyBar returns the realtime daily bar of the
// convertible bonds since the market opened, including the number of trades
// and, on request, the best ask and bid.
//
// API: rt_cb_k, see https://tushare.pro/document/2?doc_id=538.
// The API requires a separately granted permission and returns at most 2000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *BondAPI) ConvertibleBondRealtimeDailyBar(ctx context.Context, params *ConvertibleBondRealtimeDailyBarParams, opts ...*RequestOption) (ConvertibleBondRealtimeDailyBarList, error) {
	if params == nil {
		params = &ConvertibleBondRealtimeDailyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: convertibleBondRealtimeDailyBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(ConvertibleBondRealtimeDailyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
