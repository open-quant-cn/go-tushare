package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fx_daily response.
const (
	FXDailyBarFieldTSCode    = "ts_code"
	FXDailyBarFieldTradeDate = "trade_date"
	FXDailyBarFieldBidOpen   = "bid_open"
	FXDailyBarFieldBidClose  = "bid_close"
	FXDailyBarFieldBidHigh   = "bid_high"
	FXDailyBarFieldBidLow    = "bid_low"
	FXDailyBarFieldAskOpen   = "ask_open"
	FXDailyBarFieldAskClose  = "ask_close"
	FXDailyBarFieldAskHigh   = "ask_high"
	FXDailyBarFieldAskLow    = "ask_low"
	FXDailyBarFieldTickQty   = "tick_qty"
	FXDailyBarFieldExchange  = "exchange"
)

// Values accepted by the fx_daily API.
var FxDailyBarFields = []string{
	FXDailyBarFieldTSCode,
	FXDailyBarFieldTradeDate,
	FXDailyBarFieldBidOpen,
	FXDailyBarFieldBidClose,
	FXDailyBarFieldBidHigh,
	FXDailyBarFieldBidLow,
	FXDailyBarFieldAskOpen,
	FXDailyBarFieldAskClose,
	FXDailyBarFieldAskHigh,
	FXDailyBarFieldAskLow,
	FXDailyBarFieldTickQty,
	FXDailyBarFieldExchange,
}

// FxDailyBarAPIName is the name of the fx_daily API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FxDailyBarAPIName = "fx_daily"

// FXDailyBarParams holds the input parameters of the fx_daily API.
// Every parameter is optional.
type FXDailyBarParams struct {
	// TSCode is the TS code of the instrument, for example USDCNH.FXCM.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day in GMT, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first day of the range in GMT, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range in GMT, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Exchange is the broker of the quotes, only FXCM is documented.
	Exchange string `json:"exchange,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FXDailyBarParams) validate() error {
	if err := validateDate(FxDailyBarAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(FxDailyBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(FxDailyBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(FxDailyBarFields, field) {
			return fmt.Errorf("fx_daily: unknown field %q", field)
		}
	}

	return nil
}

// FXDailyBarItem is one row of the fx_daily response.
type FXDailyBarItem struct {
	TSCode    string  `json:"ts_code"`
	TradeDate string  `json:"trade_date"`
	BidOpen   float64 `json:"bid_open"`
	BidClose  float64 `json:"bid_close"`
	BidHigh   float64 `json:"bid_high"`
	BidLow    float64 `json:"bid_low"`
	AskOpen   float64 `json:"ask_open"`
	AskClose  float64 `json:"ask_close"`
	AskHigh   float64 `json:"ask_high"`
	AskLow    float64 `json:"ask_low"`
	TickQty   int     `json:"tick_qty"`
	Exchange  string  `json:"exchange"`
}

// FXDailyBarList is a list of fx_daily rows.
type FXDailyBarList []*FXDailyBarItem

// FXDailyBar returns the daily quotes of the foreign exchange instruments.
//
// API: fx_daily, see https://tushare.pro/document/2?doc_id=179.
// The API requires 2000 points and returns at most 1000 rows per request. It
// documents no limit and offset, so the request is not paginated. It documents
// no requests per minute, so the request falls back to the base rate limit of
// the client.
//
// The dates are GMT, one day behind Beijing time. INDEX, COMMODITY, BUND and
// FX_BASKET instruments are queried with a ts_code without the .FXCM suffix
// after 20230601, only gold and silver keep the suffix.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *ForexAPI) FXDailyBar(ctx context.Context, params *FXDailyBarParams, opts ...*RequestOption) (FXDailyBarList, error) {
	if params == nil {
		params = &FXDailyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FxDailyBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FXDailyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
