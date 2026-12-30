package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the ths_daily response.
const (
	StockSectorDailyBarTHSFieldTSCode       = "ts_code"
	StockSectorDailyBarTHSFieldTradeDate    = "trade_date"
	StockSectorDailyBarTHSFieldClose        = "close"
	StockSectorDailyBarTHSFieldOpen         = "open"
	StockSectorDailyBarTHSFieldHigh         = "high"
	StockSectorDailyBarTHSFieldLow          = "low"
	StockSectorDailyBarTHSFieldPreClose     = "pre_close"
	StockSectorDailyBarTHSFieldAvgPrice     = "avg_price"
	StockSectorDailyBarTHSFieldChange       = "change"
	StockSectorDailyBarTHSFieldPctChange    = "pct_change"
	StockSectorDailyBarTHSFieldVol          = "vol"
	StockSectorDailyBarTHSFieldTurnoverRate = "turnover_rate"
	StockSectorDailyBarTHSFieldTotalMV      = "total_mv"
	StockSectorDailyBarTHSFieldFloatMV      = "float_mv"
)

// Values accepted by the ths_daily API.
var StockSectorDailyBarTHSFields = []string{
	StockSectorDailyBarTHSFieldTSCode,
	StockSectorDailyBarTHSFieldTradeDate,
	StockSectorDailyBarTHSFieldClose,
	StockSectorDailyBarTHSFieldOpen,
	StockSectorDailyBarTHSFieldHigh,
	StockSectorDailyBarTHSFieldLow,
	StockSectorDailyBarTHSFieldPreClose,
	StockSectorDailyBarTHSFieldAvgPrice,
	StockSectorDailyBarTHSFieldChange,
	StockSectorDailyBarTHSFieldPctChange,
	StockSectorDailyBarTHSFieldVol,
	StockSectorDailyBarTHSFieldTurnoverRate,
	StockSectorDailyBarTHSFieldTotalMV,
	StockSectorDailyBarTHSFieldFloatMV,
}

// StockSectorDailyBarTHSAPIName is the name of the ths_daily API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockSectorDailyBarTHSAPIName = "ths_daily"

// StockSectorDailyBarTHSParams holds the input parameters of the ths_daily API.
// Every parameter is optional.
type StockSectorDailyBarTHSParams struct {
	// TSCode is the code of the board index, the API does not document its format, so it is sent as is.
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
func (p *StockSectorDailyBarTHSParams) validate() error {
	if err := validateDate(StockSectorDailyBarTHSAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(StockSectorDailyBarTHSAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockSectorDailyBarTHSAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockSectorDailyBarTHSFields, field) {
			return fmt.Errorf("ths_daily: unknown field %q", field)
		}
	}

	return nil
}

// StockSectorDailyBarTHSItem is one row of the ths_daily response.
type StockSectorDailyBarTHSItem struct {
	TSCode       string  `json:"ts_code"`
	TradeDate    string  `json:"trade_date"`
	Close        float64 `json:"close"`
	Open         float64 `json:"open"`
	High         float64 `json:"high"`
	Low          float64 `json:"low"`
	PreClose     float64 `json:"pre_close"`
	AvgPrice     float64 `json:"avg_price"`
	Change       float64 `json:"change"`
	PctChange    float64 `json:"pct_change"`
	Vol          float64 `json:"vol"`
	TurnoverRate float64 `json:"turnover_rate"`
	TotalMV      float64 `json:"total_mv"`
	FloatMV      float64 `json:"float_mv"`
}

// StockSectorDailyBarTHSList is a list of ths_daily rows.
type StockSectorDailyBarTHSList []*StockSectorDailyBarTHSItem

// SectorDailyBarTHS returns the daily bars of the board indexes of
// Tonghuashun, the data is updated at 19:20 and 21:00 every day.
//
// API: ths_daily, see https://tushare.pro/document/2?doc_id=260.
// The API requires 6000 points and returns at most 3000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) SectorDailyBarTHS(ctx context.Context, params *StockSectorDailyBarTHSParams, opts ...*RequestOption) (StockSectorDailyBarTHSList, error) {
	if params == nil {
		params = &StockSectorDailyBarTHSParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockSectorDailyBarTHSAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockSectorDailyBarTHSList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
