package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fut_daily response.
const (
	FuturesDailyBarFieldTSCode     = "ts_code"
	FuturesDailyBarFieldTradeDate  = "trade_date"
	FuturesDailyBarFieldPreClose   = "pre_close"
	FuturesDailyBarFieldPreSettle  = "pre_settle"
	FuturesDailyBarFieldOpen       = "open"
	FuturesDailyBarFieldHigh       = "high"
	FuturesDailyBarFieldLow        = "low"
	FuturesDailyBarFieldClose      = "close"
	FuturesDailyBarFieldSettle     = "settle"
	FuturesDailyBarFieldChange1    = "change1"
	FuturesDailyBarFieldChange2    = "change2"
	FuturesDailyBarFieldVol        = "vol"
	FuturesDailyBarFieldAmount     = "amount"
	FuturesDailyBarFieldOI         = "oi"
	FuturesDailyBarFieldOIChg      = "oi_chg"
	FuturesDailyBarFieldDelvSettle = "delv_settle"
)

// Values accepted by the fut_daily API.
var (
	FuturesDailyBarExchanges = []Exchange{ExchangeCFFEX, ExchangeDCE, ExchangeCZCE, ExchangeSHFE, ExchangeINE, ExchangeGFEX}
	FuturesDailyBarFields    = []string{
		FuturesDailyBarFieldTSCode,
		FuturesDailyBarFieldTradeDate,
		FuturesDailyBarFieldPreClose,
		FuturesDailyBarFieldPreSettle,
		FuturesDailyBarFieldOpen,
		FuturesDailyBarFieldHigh,
		FuturesDailyBarFieldLow,
		FuturesDailyBarFieldClose,
		FuturesDailyBarFieldSettle,
		FuturesDailyBarFieldChange1,
		FuturesDailyBarFieldChange2,
		FuturesDailyBarFieldVol,
		FuturesDailyBarFieldAmount,
		FuturesDailyBarFieldOI,
		FuturesDailyBarFieldOIChg,
		FuturesDailyBarFieldDelvSettle,
	}
)

// FuturesDailyBarAPIName is the name of the fut_daily API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FuturesDailyBarAPIName = "fut_daily"

// FuturesDailyBarParams holds the input parameters of the fut_daily API.
// Every parameter is optional.
type FuturesDailyBarParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// TSCode is the TS contract code, for example CU1811.SHF.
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
func (p *FuturesDailyBarParams) validate() error {
	if err := validateDate(FuturesDailyBarAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if p.Exchange != "" && !slices.Contains(FuturesDailyBarExchanges, p.Exchange) {
		return fmt.Errorf("fut_daily: invalid exchange %q", p.Exchange)
	}
	if err := validateDate(FuturesDailyBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(FuturesDailyBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(FuturesDailyBarFields, field) {
			return fmt.Errorf("fut_daily: unknown field %q", field)
		}
	}

	return nil
}

// FuturesDailyBarItem is one row of the fut_daily response.
type FuturesDailyBarItem struct {
	TSCode     string  `json:"ts_code"`
	TradeDate  string  `json:"trade_date"`
	PreClose   float64 `json:"pre_close"`
	PreSettle  float64 `json:"pre_settle"`
	Open       float64 `json:"open"`
	High       float64 `json:"high"`
	Low        float64 `json:"low"`
	Close      float64 `json:"close"`
	Settle     float64 `json:"settle"`
	Change1    float64 `json:"change1"`
	Change2    float64 `json:"change2"`
	Vol        float64 `json:"vol"`
	Amount     float64 `json:"amount"`
	OI         float64 `json:"oi"`
	OIChg      float64 `json:"oi_chg"`
	DelvSettle float64 `json:"delv_settle"`
}

// FuturesDailyBarList is a list of fut_daily rows.
type FuturesDailyBarList []*FuturesDailyBarItem

// FuturesDailyBar returns the daily quotes of the futures contracts, the data
// starts on 1995-04-17.
//
// API: fut_daily, see https://tushare.pro/document/2?doc_id=138.
// The API requires 2000 points and returns at most 2000 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FuturesAPI) FuturesDailyBar(ctx context.Context, params *FuturesDailyBarParams, opts ...*RequestOption) (FuturesDailyBarList, error) {
	if params == nil {
		params = &FuturesDailyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FuturesDailyBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FuturesDailyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
