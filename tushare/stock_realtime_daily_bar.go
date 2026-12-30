package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the rt_k response.
const (
	StockRealtimeDailyBarFieldTSCode     = "ts_code"
	StockRealtimeDailyBarFieldName       = "name"
	StockRealtimeDailyBarFieldPreClose   = "pre_close"
	StockRealtimeDailyBarFieldHigh       = "high"
	StockRealtimeDailyBarFieldOpen       = "open"
	StockRealtimeDailyBarFieldLow        = "low"
	StockRealtimeDailyBarFieldClose      = "close"
	StockRealtimeDailyBarFieldVol        = "vol"
	StockRealtimeDailyBarFieldAmount     = "amount"
	StockRealtimeDailyBarFieldNum        = "num"
	StockRealtimeDailyBarFieldAskPrice1  = "ask_price1"
	StockRealtimeDailyBarFieldAskVolume1 = "ask_volume1"
	StockRealtimeDailyBarFieldBidPrice1  = "bid_price1"
	StockRealtimeDailyBarFieldBidVolume1 = "bid_volume1"
	StockRealtimeDailyBarFieldTradeTime  = "trade_time"
)

// Values accepted by the rt_k API.
var (
	stockRealtimeDailyBarFields = []string{
		StockRealtimeDailyBarFieldTSCode,
		StockRealtimeDailyBarFieldName,
		StockRealtimeDailyBarFieldPreClose,
		StockRealtimeDailyBarFieldHigh,
		StockRealtimeDailyBarFieldOpen,
		StockRealtimeDailyBarFieldLow,
		StockRealtimeDailyBarFieldClose,
		StockRealtimeDailyBarFieldVol,
		StockRealtimeDailyBarFieldAmount,
		StockRealtimeDailyBarFieldNum,
		StockRealtimeDailyBarFieldAskPrice1,
		StockRealtimeDailyBarFieldAskVolume1,
		StockRealtimeDailyBarFieldBidPrice1,
		StockRealtimeDailyBarFieldBidVolume1,
		StockRealtimeDailyBarFieldTradeTime,
	}
)

// stockRealtimeDailyBarAPIName is the name of the rt_k API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockRealtimeDailyBarAPIName = "rt_k"

// StockRealtimeDailyBarParams holds the input parameters of the rt_k API.
// TSCode is required.
type StockRealtimeDailyBarParams struct {
	// TSCode is one TS stock code, several codes separated by commas or a
	// wildcard, for example 6*.SH for every stock of the Shanghai Stock Exchange.
	TSCode string `json:"ts_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockRealtimeDailyBarParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("rt_k: ts_code is required")
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockRealtimeDailyBarFields, field) {
			return fmt.Errorf("rt_k: unknown field %q", field)
		}
	}

	return nil
}

// StockRealtimeDailyBarItem is one row of the rt_k response.
type StockRealtimeDailyBarItem struct {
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

// StockRealtimeDailyBarList is a list of rt_k rows.
type StockRealtimeDailyBarList []*StockRealtimeDailyBarItem

// RealtimeDailyBar returns the realtime daily bar of the A shares since the
// market opened, including the number of trades and, on request, the best ask
// and bid.
//
// API: rt_k, see https://tushare.pro/document/2?doc_id=372.
// The API requires a separately granted permission and returns at most 6000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) RealtimeDailyBar(ctx context.Context, params *StockRealtimeDailyBarParams, opts ...*RequestOption) (StockRealtimeDailyBarList, error) {
	if params == nil {
		params = &StockRealtimeDailyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockRealtimeDailyBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockRealtimeDailyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
