package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fut_daily_adj response.
const (
	FuturesAdjustedDailyBarFieldTSCode     = "ts_code"
	FuturesAdjustedDailyBarFieldTradeDate  = "trade_date"
	FuturesAdjustedDailyBarFieldPreClose   = "pre_close"
	FuturesAdjustedDailyBarFieldPreSettle  = "pre_settle"
	FuturesAdjustedDailyBarFieldOpen       = "open"
	FuturesAdjustedDailyBarFieldHigh       = "high"
	FuturesAdjustedDailyBarFieldLow        = "low"
	FuturesAdjustedDailyBarFieldClose      = "close"
	FuturesAdjustedDailyBarFieldSettle     = "settle"
	FuturesAdjustedDailyBarFieldChange1    = "change1"
	FuturesAdjustedDailyBarFieldChange2    = "change2"
	FuturesAdjustedDailyBarFieldVol        = "vol"
	FuturesAdjustedDailyBarFieldAmount     = "amount"
	FuturesAdjustedDailyBarFieldOI         = "oi"
	FuturesAdjustedDailyBarFieldOIChg      = "oi_chg"
	FuturesAdjustedDailyBarFieldDelvSettle = "delv_settle"
	FuturesAdjustedDailyBarFieldExchange   = "exchange"
)

// Values accepted by the fut_daily_adj API.
var (
	FuturesAdjustedDailyBarExchanges = []Exchange{ExchangeCFFEX, ExchangeDCE, ExchangeCZCE, ExchangeSHFE, ExchangeINE, ExchangeGFEX}
	FuturesAdjustedDailyBarFields    = []string{
		FuturesAdjustedDailyBarFieldTSCode,
		FuturesAdjustedDailyBarFieldTradeDate,
		FuturesAdjustedDailyBarFieldPreClose,
		FuturesAdjustedDailyBarFieldPreSettle,
		FuturesAdjustedDailyBarFieldOpen,
		FuturesAdjustedDailyBarFieldHigh,
		FuturesAdjustedDailyBarFieldLow,
		FuturesAdjustedDailyBarFieldClose,
		FuturesAdjustedDailyBarFieldSettle,
		FuturesAdjustedDailyBarFieldChange1,
		FuturesAdjustedDailyBarFieldChange2,
		FuturesAdjustedDailyBarFieldVol,
		FuturesAdjustedDailyBarFieldAmount,
		FuturesAdjustedDailyBarFieldOI,
		FuturesAdjustedDailyBarFieldOIChg,
		FuturesAdjustedDailyBarFieldDelvSettle,
		FuturesAdjustedDailyBarFieldExchange,
	}
)

// FuturesAdjustedDailyBarAPIName is the name of the fut_daily_adj API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FuturesAdjustedDailyBarAPIName = "fut_daily_adj"

// FuturesAdjustedDailyBarParams holds the input parameters of the
// fut_daily_adj API. Every parameter is optional.
type FuturesAdjustedDailyBarParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// TSCode is the TS contract code, for example IF.CFX.
	TSCode string `json:"ts_code,omitempty"`
	// Exchange is the exchange code of the contracts.
	Exchange Exchange `json:"exchange,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FuturesAdjustedDailyBarParams) validate() error {
	if err := validateDate(FuturesAdjustedDailyBarAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if p.Exchange != "" && !slices.Contains(FuturesAdjustedDailyBarExchanges, p.Exchange) {
		return fmt.Errorf("fut_daily_adj: invalid exchange %q", p.Exchange)
	}
	if err := validateDate(FuturesAdjustedDailyBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(FuturesAdjustedDailyBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(FuturesAdjustedDailyBarFields, field) {
			return fmt.Errorf("fut_daily_adj: unknown field %q", field)
		}
	}

	return nil
}

// FuturesAdjustedDailyBarItem is one row of the fut_daily_adj response.
type FuturesAdjustedDailyBarItem struct {
	TSCode     string   `json:"ts_code"`
	TradeDate  string   `json:"trade_date"`
	PreClose   float64  `json:"pre_close"`
	PreSettle  float64  `json:"pre_settle"`
	Open       float64  `json:"open"`
	High       float64  `json:"high"`
	Low        float64  `json:"low"`
	Close      float64  `json:"close"`
	Settle     float64  `json:"settle"`
	Change1    float64  `json:"change1"`
	Change2    float64  `json:"change2"`
	Vol        float64  `json:"vol"`
	Amount     float64  `json:"amount"`
	OI         float64  `json:"oi"`
	OIChg      float64  `json:"oi_chg"`
	DelvSettle float64  `json:"delv_settle"`
	Exchange   Exchange `json:"exchange"`
}

// FuturesAdjustedDailyBarList is a list of fut_daily_adj rows.
type FuturesAdjustedDailyBarList []*FuturesAdjustedDailyBarItem

// FuturesAdjustedDailyBar returns the backward adjusted daily quotes of the
// main futures contracts.
//
// API: fut_daily_adj, see https://tushare.pro/document/2?doc_id=492.
// The API requires 5000 points and returns at most 3000 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FuturesAPI) FuturesAdjustedDailyBar(ctx context.Context, params *FuturesAdjustedDailyBarParams, opts ...*RequestOption) (FuturesAdjustedDailyBarList, error) {
	if params == nil {
		params = &FuturesAdjustedDailyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FuturesAdjustedDailyBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FuturesAdjustedDailyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
