package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the hk_daily_adj response.
const (
	HKAdjustedDailyBarFieldTSCode        = "ts_code"
	HKAdjustedDailyBarFieldTradeDate     = "trade_date"
	HKAdjustedDailyBarFieldClose         = "close"
	HKAdjustedDailyBarFieldOpen          = "open"
	HKAdjustedDailyBarFieldHigh          = "high"
	HKAdjustedDailyBarFieldLow           = "low"
	HKAdjustedDailyBarFieldPreClose      = "pre_close"
	HKAdjustedDailyBarFieldChange        = "change"
	HKAdjustedDailyBarFieldPctChange     = "pct_change"
	HKAdjustedDailyBarFieldVol           = "vol"
	HKAdjustedDailyBarFieldAmount        = "amount"
	HKAdjustedDailyBarFieldVwap          = "vwap"
	HKAdjustedDailyBarFieldAdjFactor     = "adj_factor"
	HKAdjustedDailyBarFieldTurnoverRatio = "turnover_ratio"
	HKAdjustedDailyBarFieldFreeShare     = "free_share"
	HKAdjustedDailyBarFieldTotalShare    = "total_share"
	HKAdjustedDailyBarFieldFreeMv        = "free_mv"
	HKAdjustedDailyBarFieldTotalMv       = "total_mv"
)

// Values accepted by the hk_daily_adj API.
var (
	hkAdjustedDailyBarFields = []string{
		HKAdjustedDailyBarFieldTSCode,
		HKAdjustedDailyBarFieldTradeDate,
		HKAdjustedDailyBarFieldClose,
		HKAdjustedDailyBarFieldOpen,
		HKAdjustedDailyBarFieldHigh,
		HKAdjustedDailyBarFieldLow,
		HKAdjustedDailyBarFieldPreClose,
		HKAdjustedDailyBarFieldChange,
		HKAdjustedDailyBarFieldPctChange,
		HKAdjustedDailyBarFieldVol,
		HKAdjustedDailyBarFieldAmount,
		HKAdjustedDailyBarFieldVwap,
		HKAdjustedDailyBarFieldAdjFactor,
		HKAdjustedDailyBarFieldTurnoverRatio,
		HKAdjustedDailyBarFieldFreeShare,
		HKAdjustedDailyBarFieldTotalShare,
		HKAdjustedDailyBarFieldFreeMv,
		HKAdjustedDailyBarFieldTotalMv,
	}
)

// hkAdjustedDailyBarAPIName is the name of the hk_daily_adj API, it also keys the
// rate limit declared by the API in apiRateLimits.
const hkAdjustedDailyBarAPIName = "hk_daily_adj"

// HKAdjustedDailyBarParams holds the input parameters of the hk_daily_adj
// API. Every parameter is optional.
type HKAdjustedDailyBarParams struct {
	// TSCode is the TS code of the Hong Kong stock.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *HKAdjustedDailyBarParams) validate() error {
	if err := validateDate(hkAdjustedDailyBarAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(hkAdjustedDailyBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(hkAdjustedDailyBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(hkAdjustedDailyBarFields, field) {
			return fmt.Errorf("hk_daily_adj: unknown field %q", field)
		}
	}

	return nil
}

// HKAdjustedDailyBarItem is one row of the hk_daily_adj response.
type HKAdjustedDailyBarItem struct {
	TSCode        string  `json:"ts_code"`
	TradeDate     string  `json:"trade_date"`
	Close         float64 `json:"close"`
	Open          float64 `json:"open"`
	High          float64 `json:"high"`
	Low           float64 `json:"low"`
	PreClose      float64 `json:"pre_close"`
	Change        float64 `json:"change"`
	PctChange     float64 `json:"pct_change"`
	Vol           int     `json:"vol"`
	Amount        float64 `json:"amount"`
	Vwap          float64 `json:"vwap"`
	AdjFactor     float64 `json:"adj_factor"`
	TurnoverRatio float64 `json:"turnover_ratio"`
	FreeShare     int     `json:"free_share"`
	TotalShare    int     `json:"total_share"`
	FreeMv        float64 `json:"free_mv"`
	TotalMv       float64 `json:"total_mv"`
}

// HKAdjustedDailyBarList is a list of hk_daily_adj rows.
type HKAdjustedDailyBarList []*HKAdjustedDailyBarItem

// HKAdjustedDailyBar returns the adjusted daily quotes of the Hong Kong
// stocks, including the share capital, the market value and the turnover.
//
// API: hk_daily_adj, see https://tushare.pro/document/2?doc_id=339.
// The API requires a separately granted permission and returns at most 6000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The documentation mentions pagination but lists no limit and offset
// parameters, so the request is not paginated.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) HKAdjustedDailyBar(ctx context.Context, params *HKAdjustedDailyBarParams, opts ...*RequestOption) (HKAdjustedDailyBarList, error) {
	if params == nil {
		params = &HKAdjustedDailyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: hkAdjustedDailyBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(HKAdjustedDailyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
