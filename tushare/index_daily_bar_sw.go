package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the sw_daily response.
const (
	IndexDailyBarSWFieldTSCode    = "ts_code"
	IndexDailyBarSWFieldTradeDate = "trade_date"
	IndexDailyBarSWFieldName      = "name"
	IndexDailyBarSWFieldOpen      = "open"
	IndexDailyBarSWFieldLow       = "low"
	IndexDailyBarSWFieldHigh      = "high"
	IndexDailyBarSWFieldClose     = "close"
	IndexDailyBarSWFieldChange    = "change"
	IndexDailyBarSWFieldPctChange = "pct_change"
	IndexDailyBarSWFieldVol       = "vol"
	IndexDailyBarSWFieldAmount    = "amount"
	IndexDailyBarSWFieldPE        = "pe"
	IndexDailyBarSWFieldPB        = "pb"
	IndexDailyBarSWFieldFloatMV   = "float_mv"
	IndexDailyBarSWFieldTotalMV   = "total_mv"
)

// Values accepted by the sw_daily API.
var indexDailyBarSWFields = []string{
	IndexDailyBarSWFieldTSCode,
	IndexDailyBarSWFieldTradeDate,
	IndexDailyBarSWFieldName,
	IndexDailyBarSWFieldOpen,
	IndexDailyBarSWFieldLow,
	IndexDailyBarSWFieldHigh,
	IndexDailyBarSWFieldClose,
	IndexDailyBarSWFieldChange,
	IndexDailyBarSWFieldPctChange,
	IndexDailyBarSWFieldVol,
	IndexDailyBarSWFieldAmount,
	IndexDailyBarSWFieldPE,
	IndexDailyBarSWFieldPB,
	IndexDailyBarSWFieldFloatMV,
	IndexDailyBarSWFieldTotalMV,
}

// indexDailyBarSWAPIName is the name of the sw_daily API, it also keys the
// rate limit declared by the API in apiRateLimits.
const indexDailyBarSWAPIName = "sw_daily"

// IndexDailyBarSWParams holds the input parameters of the sw_daily API.
// Every parameter is optional.
type IndexDailyBarSWParams struct {
	// TSCode is the code of the industry index of Shenwan, the API does not document its format, so it is sent as is.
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
func (p *IndexDailyBarSWParams) validate() error {
	if err := validateDate(indexDailyBarSWAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(indexDailyBarSWAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(indexDailyBarSWAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(indexDailyBarSWFields, field) {
			return fmt.Errorf("sw_daily: unknown field %q", field)
		}
	}

	return nil
}

// IndexDailyBarSWItem is one row of the sw_daily response.
type IndexDailyBarSWItem struct {
	TSCode    string  `json:"ts_code"`
	TradeDate string  `json:"trade_date"`
	Name      string  `json:"name"`
	Open      float64 `json:"open"`
	Low       float64 `json:"low"`
	High      float64 `json:"high"`
	Close     float64 `json:"close"`
	Change    float64 `json:"change"`
	PctChange float64 `json:"pct_change"`
	Vol       float64 `json:"vol"`
	Amount    float64 `json:"amount"`
	PE        float64 `json:"pe"`
	PB        float64 `json:"pb"`
	FloatMV   float64 `json:"float_mv"`
	TotalMV   float64 `json:"total_mv"`
}

// IndexDailyBarSWList is a list of sw_daily rows.
type IndexDailyBarSWList []*IndexDailyBarSWItem

// DailyBarSW returns the daily quotes of the industry indexes of Shenwan, the
// 2021 version is returned by default and the data is updated at 18:30 on
// every trading day.
//
// API: sw_daily, see https://tushare.pro/document/2?doc_id=327.
// The API requires 5000 points and returns at most 4000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *IndexAPI) DailyBarSW(ctx context.Context, params *IndexDailyBarSWParams, opts ...*RequestOption) (IndexDailyBarSWList, error) {
	if params == nil {
		params = &IndexDailyBarSWParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: indexDailyBarSWAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(IndexDailyBarSWList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
