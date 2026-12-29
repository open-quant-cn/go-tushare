package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fut_trade_param_cfx response.
const (
	FuturesTradingParamsCFFEXFieldTSCode          = "ts_code"
	FuturesTradingParamsCFFEXFieldTradeDate       = "trade_date"
	FuturesTradingParamsCFFEXFieldExchange        = "exchange"
	FuturesTradingParamsCFFEXFieldTradeType       = "trade_type"
	FuturesTradingParamsCFFEXFieldTradeMonth      = "trade_month"
	FuturesTradingParamsCFFEXFieldListingDate     = "listing_date"
	FuturesTradingParamsCFFEXFieldProductID       = "product_id"
	FuturesTradingParamsCFFEXFieldUpperLimit      = "upper_limit"
	FuturesTradingParamsCFFEXFieldLowerLimit      = "lower_limit"
	FuturesTradingParamsCFFEXFieldEndTradeDate    = "end_trade_date"
	FuturesTradingParamsCFFEXFieldBasisPrice      = "basis_price"
	FuturesTradingParamsCFFEXFieldLongLimit       = "long_limit"
	FuturesTradingParamsCFFEXFieldUpperLimitPrice = "upper_limit_price"
	FuturesTradingParamsCFFEXFieldLowerLimitPrice = "lower_limit_price"
)

// Values accepted by the fut_trade_param_cfx API.
var (
	futuresTradingParamsCFFEXFields = []string{
		FuturesTradingParamsCFFEXFieldTSCode,
		FuturesTradingParamsCFFEXFieldTradeDate,
		FuturesTradingParamsCFFEXFieldExchange,
		FuturesTradingParamsCFFEXFieldTradeType,
		FuturesTradingParamsCFFEXFieldTradeMonth,
		FuturesTradingParamsCFFEXFieldListingDate,
		FuturesTradingParamsCFFEXFieldProductID,
		FuturesTradingParamsCFFEXFieldUpperLimit,
		FuturesTradingParamsCFFEXFieldLowerLimit,
		FuturesTradingParamsCFFEXFieldEndTradeDate,
		FuturesTradingParamsCFFEXFieldBasisPrice,
		FuturesTradingParamsCFFEXFieldLongLimit,
		FuturesTradingParamsCFFEXFieldUpperLimitPrice,
		FuturesTradingParamsCFFEXFieldLowerLimitPrice,
	}
)

// futuresTradingParamsCFFEXAPIName is the name of the fut_trade_param_cfx API, it also keys the
// rate limit declared by the API in apiRateLimits.
const futuresTradingParamsCFFEXAPIName = "fut_trade_param_cfx"

// FuturesTradingParamsCFFEXParams holds the input parameters of the
// fut_trade_param_cfx API. Every parameter is optional.
type FuturesTradingParamsCFFEXParams struct {
	// TSCode is the TS contract code, for example TL2703.CFX.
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
func (p *FuturesTradingParamsCFFEXParams) validate() error {
	if err := validateDate(futuresTradingParamsCFFEXAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(futuresTradingParamsCFFEXAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(futuresTradingParamsCFFEXAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(futuresTradingParamsCFFEXFields, field) {
			return fmt.Errorf("fut_trade_param_cfx: unknown field %q", field)
		}
	}

	return nil
}

// FuturesTradingParamsCFFEXItem is one row of the fut_trade_param_cfx response.
type FuturesTradingParamsCFFEXItem struct {
	TSCode          string   `json:"ts_code"`
	TradeDate       string   `json:"trade_date"`
	Exchange        Exchange `json:"exchange"`
	TradeType       string   `json:"trade_type"`
	TradeMonth      string   `json:"trade_month"`
	ListingDate     string   `json:"listing_date"`
	ProductID       string   `json:"product_id"`
	UpperLimit      string   `json:"upper_limit"`
	LowerLimit      string   `json:"lower_limit"`
	EndTradeDate    string   `json:"end_trade_date"`
	BasisPrice      string   `json:"basis_price"`
	LongLimit       string   `json:"long_limit"`
	UpperLimitPrice string   `json:"upper_limit_price"`
	LowerLimitPrice string   `json:"lower_limit_price"`
}

// FuturesTradingParamsCFFEXList is a list of fut_trade_param_cfx rows.
type FuturesTradingParamsCFFEXList []*FuturesTradingParamsCFFEXItem

// FuturesTradingParamsCFFEX returns the daily trading parameters of the
// futures and options contracts of the China Financial Futures Exchange.
//
// API: fut_trade_param_cfx, see https://tushare.pro/document/2?doc_id=500.
// The API requires 5000 points and returns at most 3000 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The API documents every numeric column as a string, so the limits and the
// prices are returned as strings.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FuturesAPI) FuturesTradingParamsCFFEX(ctx context.Context, params *FuturesTradingParamsCFFEXParams, opts ...*RequestOption) (FuturesTradingParamsCFFEXList, error) {
	if params == nil {
		params = &FuturesTradingParamsCFFEXParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: futuresTradingParamsCFFEXAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FuturesTradingParamsCFFEXList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
