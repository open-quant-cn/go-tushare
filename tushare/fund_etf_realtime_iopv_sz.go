package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the rt_etf_sz_iopv response.
const (
	FundETFRealtimeIOPVSZFieldTradeTime = "trade_time"
	FundETFRealtimeIOPVSZFieldTSCode    = "ts_code"
	FundETFRealtimeIOPVSZFieldVol       = "vol"
	FundETFRealtimeIOPVSZFieldNum       = "num"
	FundETFRealtimeIOPVSZFieldAmount    = "amount"
	FundETFRealtimeIOPVSZFieldPrice     = "price"
	FundETFRealtimeIOPVSZFieldIopv      = "iopv"
	FundETFRealtimeIOPVSZFieldPreIopv   = "pre_iopv"
	FundETFRealtimeIOPVSZFieldBuyNum    = "buy_num"
	FundETFRealtimeIOPVSZFieldBuyVol    = "buy_vol"
	FundETFRealtimeIOPVSZFieldSellNum   = "sell_num"
	FundETFRealtimeIOPVSZFieldSellVol   = "sell_vol"
)

// Values accepted by the rt_etf_sz_iopv API.
var (
	FundETFRealtimeIOPVSZFields = []string{
		FundETFRealtimeIOPVSZFieldTradeTime,
		FundETFRealtimeIOPVSZFieldTSCode,
		FundETFRealtimeIOPVSZFieldVol,
		FundETFRealtimeIOPVSZFieldNum,
		FundETFRealtimeIOPVSZFieldAmount,
		FundETFRealtimeIOPVSZFieldPrice,
		FundETFRealtimeIOPVSZFieldIopv,
		FundETFRealtimeIOPVSZFieldPreIopv,
		FundETFRealtimeIOPVSZFieldBuyNum,
		FundETFRealtimeIOPVSZFieldBuyVol,
		FundETFRealtimeIOPVSZFieldSellNum,
		FundETFRealtimeIOPVSZFieldSellVol,
	}
)

// FundETFRealtimeIOPVSZAPIName is the name of the rt_etf_sz_iopv API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FundETFRealtimeIOPVSZAPIName = "rt_etf_sz_iopv"

// FundETFRealtimeIOPVSZParams holds the input parameters of the
// rt_etf_sz_iopv API. Every parameter is optional.
type FundETFRealtimeIOPVSZParams struct {
	// TSCode is one ETF code or several codes separated by commas, every ETF of
	// the Shenzhen market is returned when it is empty.
	TSCode string `json:"ts_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FundETFRealtimeIOPVSZParams) validate() error {
	for _, field := range p.Fields {
		if !slices.Contains(FundETFRealtimeIOPVSZFields, field) {
			return fmt.Errorf("rt_etf_sz_iopv: unknown field %q", field)
		}
	}

	return nil
}

// FundETFRealtimeIOPVSZItem is one row of the rt_etf_sz_iopv response.
type FundETFRealtimeIOPVSZItem struct {
	TradeTime string  `json:"trade_time"`
	TSCode    string  `json:"ts_code"`
	Vol       float64 `json:"vol"`
	Num       int     `json:"num"`
	Amount    float64 `json:"amount"`
	Price     float64 `json:"price"`
	Iopv      float64 `json:"iopv"`
	PreIopv   float64 `json:"pre_iopv"`
	BuyNum    int     `json:"buy_num"`
	BuyVol    float64 `json:"buy_vol"`
	SellNum   int     `json:"sell_num"`
	SellVol   float64 `json:"sell_vol"`
}

// FundETFRealtimeIOPVSZList is a list of rt_etf_sz_iopv rows.
type FundETFRealtimeIOPVSZList []*FundETFRealtimeIOPVSZItem

// ETFRealtimeIOPVSZ returns the realtime indicative net asset value and the
// subscription and redemption data of the ETFs of the Shenzhen market.
//
// API: rt_etf_sz_iopv, see https://tushare.pro/document/2?doc_id=454.
// The API requires a separately granted permission and returns at most 5000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) ETFRealtimeIOPVSZ(ctx context.Context, params *FundETFRealtimeIOPVSZParams, opts ...*RequestOption) (FundETFRealtimeIOPVSZList, error) {
	if params == nil {
		params = &FundETFRealtimeIOPVSZParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FundETFRealtimeIOPVSZAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundETFRealtimeIOPVSZList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
