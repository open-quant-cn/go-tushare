package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the ft_limit response.
const (
	FuturesDailyPriceLimitFieldTradeDate = "trade_date"
	FuturesDailyPriceLimitFieldTSCode    = "ts_code"
	FuturesDailyPriceLimitFieldName      = "name"
	FuturesDailyPriceLimitFieldUpLimit   = "up_limit"
	FuturesDailyPriceLimitFieldDownLimit = "down_limit"
	FuturesDailyPriceLimitFieldMRatio    = "m_ratio"
	FuturesDailyPriceLimitFieldCont      = "cont"
	FuturesDailyPriceLimitFieldExchange  = "exchange"
)

// Values accepted by the ft_limit API.
var (
	futuresDailyPriceLimitExchanges = []Exchange{ExchangeCFFEX, ExchangeDCE, ExchangeCZCE, ExchangeSHFE, ExchangeINE, ExchangeGFEX}
	futuresDailyPriceLimitFields    = []string{
		FuturesDailyPriceLimitFieldTradeDate,
		FuturesDailyPriceLimitFieldTSCode,
		FuturesDailyPriceLimitFieldName,
		FuturesDailyPriceLimitFieldUpLimit,
		FuturesDailyPriceLimitFieldDownLimit,
		FuturesDailyPriceLimitFieldMRatio,
		FuturesDailyPriceLimitFieldCont,
		FuturesDailyPriceLimitFieldExchange,
	}
)

// futuresDailyPriceLimitAPIName is the name of the ft_limit API, it also keys the
// rate limit declared by the API in apiRateLimits.
const futuresDailyPriceLimitAPIName = "ft_limit"

// FuturesDailyPriceLimitParams holds the input parameters of the ft_limit
// API. Every parameter is optional.
type FuturesDailyPriceLimitParams struct {
	// TSCode is the TS contract code, for example CU2501.SHF.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Cont is the code of the product, for example CU.
	Cont string `json:"cont,omitempty"`
	// Exchange is the exchange code of the contracts.
	Exchange Exchange `json:"exchange,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FuturesDailyPriceLimitParams) validate() error {
	if err := validateDate(futuresDailyPriceLimitAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(futuresDailyPriceLimitAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(futuresDailyPriceLimitAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if p.Exchange != "" && !slices.Contains(futuresDailyPriceLimitExchanges, p.Exchange) {
		return fmt.Errorf("ft_limit: invalid exchange %q", p.Exchange)
	}
	for _, field := range p.Fields {
		if !slices.Contains(futuresDailyPriceLimitFields, field) {
			return fmt.Errorf("ft_limit: unknown field %q", field)
		}
	}

	return nil
}

// FuturesDailyPriceLimitItem is one row of the ft_limit response.
type FuturesDailyPriceLimitItem struct {
	TradeDate string   `json:"trade_date"`
	TSCode    string   `json:"ts_code"`
	Name      string   `json:"name"`
	UpLimit   float64  `json:"up_limit"`
	DownLimit float64  `json:"down_limit"`
	MRatio    float64  `json:"m_ratio"`
	Cont      string   `json:"cont"`
	Exchange  Exchange `json:"exchange"`
}

// FuturesDailyPriceLimitList is a list of ft_limit rows.
type FuturesDailyPriceLimitList []*FuturesDailyPriceLimitItem

// FuturesDailyPriceLimit returns the daily price limits and the minimum
// margin rate of the futures contracts, the data starts in 2005.
//
// API: ft_limit, see https://tushare.pro/document/2?doc_id=368.
// The API requires 5000 points and returns at most 4000 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FuturesAPI) FuturesDailyPriceLimit(ctx context.Context, params *FuturesDailyPriceLimitParams, opts ...*RequestOption) (FuturesDailyPriceLimitList, error) {
	if params == nil {
		params = &FuturesDailyPriceLimitParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: futuresDailyPriceLimitAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FuturesDailyPriceLimitList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
