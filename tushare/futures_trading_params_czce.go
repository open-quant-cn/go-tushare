package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fut_trade_param response.
const (
	FuturesTradingParamsCZCEFieldTSCode            = "ts_code"
	FuturesTradingParamsCZCEFieldTradeDate         = "trade_date"
	FuturesTradingParamsCZCEFieldExchange          = "exchange"
	FuturesTradingParamsCZCEFieldTradeUnit         = "trade_unit"
	FuturesTradingParamsCZCEFieldTickSize          = "tick_size"
	FuturesTradingParamsCZCEFieldPreSettlePrice    = "pre_settle_price"
	FuturesTradingParamsCZCEFieldPriceLimit        = "price_limit"
	FuturesTradingParamsCZCEFieldPositionLimit     = "position_limit"
	FuturesTradingParamsCZCEFieldTradeLimit        = "trade_limit"
	FuturesTradingParamsCZCEFieldMinOrderQty       = "min_order_qty"
	FuturesTradingParamsCZCEFieldMaxLimitOrderQty  = "max_limit_order_qty"
	FuturesTradingParamsCZCEFieldMaxMarketOrderQty = "max_market_order_qty"
)

// Values accepted by the fut_trade_param API.
var (
	FuturesTradingParamsCZCEFields = []string{
		FuturesTradingParamsCZCEFieldTSCode,
		FuturesTradingParamsCZCEFieldTradeDate,
		FuturesTradingParamsCZCEFieldExchange,
		FuturesTradingParamsCZCEFieldTradeUnit,
		FuturesTradingParamsCZCEFieldTickSize,
		FuturesTradingParamsCZCEFieldPreSettlePrice,
		FuturesTradingParamsCZCEFieldPriceLimit,
		FuturesTradingParamsCZCEFieldPositionLimit,
		FuturesTradingParamsCZCEFieldTradeLimit,
		FuturesTradingParamsCZCEFieldMinOrderQty,
		FuturesTradingParamsCZCEFieldMaxLimitOrderQty,
		FuturesTradingParamsCZCEFieldMaxMarketOrderQty,
	}
)

// FuturesTradingParamsCZCEAPIName is the name of the fut_trade_param API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FuturesTradingParamsCZCEAPIName = "fut_trade_param"

// FuturesTradingParamsCZCEParams holds the input parameters of the
// fut_trade_param API. Every parameter is optional.
type FuturesTradingParamsCZCEParams struct {
	// TSCode is the TS contract code, for example PX2612.ZCE.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FuturesTradingParamsCZCEParams) validate() error {
	if err := validateDate(FuturesTradingParamsCZCEAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(FuturesTradingParamsCZCEAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(FuturesTradingParamsCZCEAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(FuturesTradingParamsCZCEFields, field) {
			return fmt.Errorf("fut_trade_param: unknown field %q", field)
		}
	}

	return nil
}

// FuturesTradingParamsCZCEItem is one row of the fut_trade_param response.
type FuturesTradingParamsCZCEItem struct {
	TSCode            string   `json:"ts_code"`
	TradeDate         string   `json:"trade_date"`
	Exchange          Exchange `json:"exchange"`
	TradeUnit         string   `json:"trade_unit"`
	TickSize          string   `json:"tick_size"`
	PreSettlePrice    string   `json:"pre_settle_price"`
	PriceLimit        string   `json:"price_limit"`
	PositionLimit     string   `json:"position_limit"`
	TradeLimit        string   `json:"trade_limit"`
	MinOrderQty       string   `json:"min_order_qty"`
	MaxLimitOrderQty  string   `json:"max_limit_order_qty"`
	MaxMarketOrderQty string   `json:"max_market_order_qty"`
}

// FuturesTradingParamsCZCEList is a list of fut_trade_param rows.
type FuturesTradingParamsCZCEList []*FuturesTradingParamsCZCEItem

// FuturesTradingParamsCZCE returns the daily trading parameters of the
// futures contracts of the Zhengzhou Commodity Exchange, the expired
// contracts are not covered.
//
// API: fut_trade_param, see https://tushare.pro/document/2?doc_id=497.
// The API requires 5000 points and returns at most 3000 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The API documents every numeric column as a string, so the prices, the
// limits and the quantities are returned as strings.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FuturesAPI) FuturesTradingParamsCZCE(ctx context.Context, params *FuturesTradingParamsCZCEParams, opts ...*RequestOption) (FuturesTradingParamsCZCEList, error) {
	if params == nil {
		params = &FuturesTradingParamsCZCEParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FuturesTradingParamsCZCEAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FuturesTradingParamsCZCEList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
