package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the sge_daily response.
const (
	SpotDailyBarSGEFieldTSCode     = "ts_code"
	SpotDailyBarSGEFieldTradeDate  = "trade_date"
	SpotDailyBarSGEFieldClose      = "close"
	SpotDailyBarSGEFieldOpen       = "open"
	SpotDailyBarSGEFieldHigh       = "high"
	SpotDailyBarSGEFieldLow        = "low"
	SpotDailyBarSGEFieldPriceAvg   = "price_avg"
	SpotDailyBarSGEFieldChange     = "change"
	SpotDailyBarSGEFieldPctChange  = "pct_change"
	SpotDailyBarSGEFieldVol        = "vol"
	SpotDailyBarSGEFieldAmount     = "amount"
	SpotDailyBarSGEFieldOI         = "oi"
	SpotDailyBarSGEFieldSettleVol  = "settle_vol"
	SpotDailyBarSGEFieldSettleDire = "settle_dire"
)

// Values accepted by the sge_daily API.
var (
	SpotDailyBarSGEFields = []string{
		SpotDailyBarSGEFieldTSCode,
		SpotDailyBarSGEFieldTradeDate,
		SpotDailyBarSGEFieldClose,
		SpotDailyBarSGEFieldOpen,
		SpotDailyBarSGEFieldHigh,
		SpotDailyBarSGEFieldLow,
		SpotDailyBarSGEFieldPriceAvg,
		SpotDailyBarSGEFieldChange,
		SpotDailyBarSGEFieldPctChange,
		SpotDailyBarSGEFieldVol,
		SpotDailyBarSGEFieldAmount,
		SpotDailyBarSGEFieldOI,
		SpotDailyBarSGEFieldSettleVol,
		SpotDailyBarSGEFieldSettleDire,
	}
)

// SpotDailyBarSGEAPIName is the name of the sge_daily API, it also keys the
// rate limit declared by the API in apiRateLimits.
const SpotDailyBarSGEAPIName = "sge_daily"

// SpotDailyBarSGEParams holds the input parameters of the sge_daily API.
// Every parameter is optional.
type SpotDailyBarSGEParams struct {
	// TSCode is the code of the spot contract, the basic information API returns
	// the codes.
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
func (p *SpotDailyBarSGEParams) validate() error {
	if err := validateDate(SpotDailyBarSGEAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(SpotDailyBarSGEAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(SpotDailyBarSGEAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(SpotDailyBarSGEFields, field) {
			return fmt.Errorf("sge_daily: unknown field %q", field)
		}
	}

	return nil
}

// SpotDailyBarSGEItem is one row of the sge_daily response.
type SpotDailyBarSGEItem struct {
	TSCode     string  `json:"ts_code"`
	TradeDate  string  `json:"trade_date"`
	Close      float64 `json:"close"`
	Open       float64 `json:"open"`
	High       float64 `json:"high"`
	Low        float64 `json:"low"`
	PriceAvg   float64 `json:"price_avg"`
	Change     float64 `json:"change"`
	PctChange  float64 `json:"pct_change"`
	Vol        float64 `json:"vol"`
	Amount     float64 `json:"amount"`
	OI         float64 `json:"oi"`
	SettleVol  float64 `json:"settle_vol"`
	SettleDire string  `json:"settle_dire"`
}

// SpotDailyBarSGEList is a list of sge_daily rows.
type SpotDailyBarSGEList []*SpotDailyBarSGEItem

// SpotDailyBarSGE returns the daily quotes of the spot contracts of the
// Shanghai Gold Exchange.
//
// API: sge_daily, see https://tushare.pro/document/2?doc_id=285.
// The API requires 2000 points and returns at most 2000 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *SpotAPI) SpotDailyBarSGE(ctx context.Context, params *SpotDailyBarSGEParams, opts ...*RequestOption) (SpotDailyBarSGEList, error) {
	if params == nil {
		params = &SpotDailyBarSGEParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: SpotDailyBarSGEAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(SpotDailyBarSGEList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
