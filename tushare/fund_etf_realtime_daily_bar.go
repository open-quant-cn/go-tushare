package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the rt_etf_k response.
const (
	FundETFRealtimeDailyBarFieldTSCode     = "ts_code"
	FundETFRealtimeDailyBarFieldName       = "name"
	FundETFRealtimeDailyBarFieldPreClose   = "pre_close"
	FundETFRealtimeDailyBarFieldHigh       = "high"
	FundETFRealtimeDailyBarFieldOpen       = "open"
	FundETFRealtimeDailyBarFieldLow        = "low"
	FundETFRealtimeDailyBarFieldClose      = "close"
	FundETFRealtimeDailyBarFieldVol        = "vol"
	FundETFRealtimeDailyBarFieldAmount     = "amount"
	FundETFRealtimeDailyBarFieldNum        = "num"
	FundETFRealtimeDailyBarFieldAskPrice1  = "ask_price1"
	FundETFRealtimeDailyBarFieldAskVolume1 = "ask_volume1"
	FundETFRealtimeDailyBarFieldBidPrice1  = "bid_price1"
	FundETFRealtimeDailyBarFieldBidVolume1 = "bid_volume1"
	FundETFRealtimeDailyBarFieldTradeTime  = "trade_time"
)

// Values accepted by the rt_etf_k API.
var (
	fundETFRealtimeDailyBarFields = []string{
		FundETFRealtimeDailyBarFieldTSCode,
		FundETFRealtimeDailyBarFieldName,
		FundETFRealtimeDailyBarFieldPreClose,
		FundETFRealtimeDailyBarFieldHigh,
		FundETFRealtimeDailyBarFieldOpen,
		FundETFRealtimeDailyBarFieldLow,
		FundETFRealtimeDailyBarFieldClose,
		FundETFRealtimeDailyBarFieldVol,
		FundETFRealtimeDailyBarFieldAmount,
		FundETFRealtimeDailyBarFieldNum,
		FundETFRealtimeDailyBarFieldAskPrice1,
		FundETFRealtimeDailyBarFieldAskVolume1,
		FundETFRealtimeDailyBarFieldBidPrice1,
		FundETFRealtimeDailyBarFieldBidVolume1,
		FundETFRealtimeDailyBarFieldTradeTime,
	}
)

// fundETFRealtimeDailyBarAPIName is the name of the rt_etf_k API, it also keys the
// rate limit declared by the API in apiRateLimits.
const fundETFRealtimeDailyBarAPIName = "rt_etf_k"

// FundETFRealtimeDailyBarParams holds the input parameters of the rt_etf_k
// API. TSCode is required.
type FundETFRealtimeDailyBarParams struct {
	// TSCode is one ETF code, several codes separated by commas or a wildcard,
	// for example 5*.SH.
	TSCode string `json:"ts_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FundETFRealtimeDailyBarParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("rt_etf_k: ts_code is required")
	}
	for _, field := range p.Fields {
		if !slices.Contains(fundETFRealtimeDailyBarFields, field) {
			return fmt.Errorf("rt_etf_k: unknown field %q", field)
		}
	}

	return nil
}

// FundETFRealtimeDailyBarItem is one row of the rt_etf_k response.
type FundETFRealtimeDailyBarItem struct {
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

// FundETFRealtimeDailyBarList is a list of rt_etf_k rows.
type FundETFRealtimeDailyBarList []*FundETFRealtimeDailyBarItem

// ETFRealtimeDailyBar returns the realtime daily bar of the ETFs since the
// market opened, including the number of trades and, on request, the best ask
// and bid.
//
// API: rt_etf_k, see https://tushare.pro/document/2?doc_id=400.
// The API requires a separately granted permission and documents no row
// limit. It documents no limit and offset, so the request is not paginated.
// It documents no frequency limit, so it falls back to the base rate limit of
// the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) ETFRealtimeDailyBar(ctx context.Context, params *FundETFRealtimeDailyBarParams, opts ...*RequestOption) (FundETFRealtimeDailyBarList, error) {
	if params == nil {
		params = &FundETFRealtimeDailyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: fundETFRealtimeDailyBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundETFRealtimeDailyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
