package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the ts_daily response.
const (
	StockSectorDailyBarTSFieldTSCode       = "ts_code"
	StockSectorDailyBarTSFieldTradeDate    = "trade_date"
	StockSectorDailyBarTSFieldOpen         = "open"
	StockSectorDailyBarTSFieldHigh         = "high"
	StockSectorDailyBarTSFieldLow          = "low"
	StockSectorDailyBarTSFieldClose        = "close"
	StockSectorDailyBarTSFieldPreClose     = "pre_close"
	StockSectorDailyBarTSFieldPctChange    = "pct_change"
	StockSectorDailyBarTSFieldVol          = "vol"
	StockSectorDailyBarTSFieldAmount       = "amount"
	StockSectorDailyBarTSFieldRise         = "rise"
	StockSectorDailyBarTSFieldVolRatio     = "vol_ratio"
	StockSectorDailyBarTSFieldTurnoverRate = "turnover_rate"
	StockSectorDailyBarTSFieldSwing        = "swing"
	StockSectorDailyBarTSFieldUpNum        = "up_num"
	StockSectorDailyBarTSFieldDownNum      = "down_num"
	StockSectorDailyBarTSFieldLimitUpNum   = "limit_up_num"
	StockSectorDailyBarTSFieldLimitDownNum = "limit_down_num"
	StockSectorDailyBarTSFieldPE           = "pe"
	StockSectorDailyBarTSFieldPB           = "pb"
	StockSectorDailyBarTSFieldFloatMV      = "float_mv"
	StockSectorDailyBarTSFieldTotalMV      = "total_mv"
	StockSectorDailyBarTSFieldLuDays       = "lu_days"
	StockSectorDailyBarTSFieldDay3         = "day3"
	StockSectorDailyBarTSFieldDay5         = "day5"
	StockSectorDailyBarTSFieldDay10        = "day10"
	StockSectorDailyBarTSFieldDay20        = "day20"
	StockSectorDailyBarTSFieldDay60        = "day60"
	StockSectorDailyBarTSFieldMtd          = "mtd"
	StockSectorDailyBarTSFieldYtd          = "ytd"
	StockSectorDailyBarTSFieldYear1        = "year1"
	StockSectorDailyBarTSFieldNewHighLow20 = "new_high_low20"
	StockSectorDailyBarTSFieldNewHighLow60 = "new_high_low60"
)

// Values accepted by the ts_daily API.
var StockSectorDailyBarTSFields = []string{
	StockSectorDailyBarTSFieldTSCode,
	StockSectorDailyBarTSFieldTradeDate,
	StockSectorDailyBarTSFieldOpen,
	StockSectorDailyBarTSFieldHigh,
	StockSectorDailyBarTSFieldLow,
	StockSectorDailyBarTSFieldClose,
	StockSectorDailyBarTSFieldPreClose,
	StockSectorDailyBarTSFieldPctChange,
	StockSectorDailyBarTSFieldVol,
	StockSectorDailyBarTSFieldAmount,
	StockSectorDailyBarTSFieldRise,
	StockSectorDailyBarTSFieldVolRatio,
	StockSectorDailyBarTSFieldTurnoverRate,
	StockSectorDailyBarTSFieldSwing,
	StockSectorDailyBarTSFieldUpNum,
	StockSectorDailyBarTSFieldDownNum,
	StockSectorDailyBarTSFieldLimitUpNum,
	StockSectorDailyBarTSFieldLimitDownNum,
	StockSectorDailyBarTSFieldPE,
	StockSectorDailyBarTSFieldPB,
	StockSectorDailyBarTSFieldFloatMV,
	StockSectorDailyBarTSFieldTotalMV,
	StockSectorDailyBarTSFieldLuDays,
	StockSectorDailyBarTSFieldDay3,
	StockSectorDailyBarTSFieldDay5,
	StockSectorDailyBarTSFieldDay10,
	StockSectorDailyBarTSFieldDay20,
	StockSectorDailyBarTSFieldDay60,
	StockSectorDailyBarTSFieldMtd,
	StockSectorDailyBarTSFieldYtd,
	StockSectorDailyBarTSFieldYear1,
	StockSectorDailyBarTSFieldNewHighLow20,
	StockSectorDailyBarTSFieldNewHighLow60,
}

// StockSectorDailyBarTSAPIName is the name of the ts_daily API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockSectorDailyBarTSAPIName = "ts_daily"

// StockSectorDailyBarTSParams holds the input parameters of the ts_daily API.
// Every parameter is optional.
type StockSectorDailyBarTSParams struct {
	// TSCode is the code of the concept board, the API documents the 800001.TS format, so it is sent as is.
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
func (p *StockSectorDailyBarTSParams) validate() error {
	if err := validateDate(StockSectorDailyBarTSAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(StockSectorDailyBarTSAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockSectorDailyBarTSAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockSectorDailyBarTSFields, field) {
			return fmt.Errorf("ts_daily: unknown field %q", field)
		}
	}

	return nil
}

// StockSectorDailyBarTSItem is one row of the ts_daily response.
type StockSectorDailyBarTSItem struct {
	TSCode       string  `json:"ts_code"`
	TradeDate    string  `json:"trade_date"`
	Open         float64 `json:"open"`
	High         float64 `json:"high"`
	Low          float64 `json:"low"`
	Close        float64 `json:"close"`
	PreClose     float64 `json:"pre_close"`
	PctChange    float64 `json:"pct_change"`
	Vol          float64 `json:"vol"`
	Amount       float64 `json:"amount"`
	Rise         float64 `json:"rise"`
	VolRatio     float64 `json:"vol_ratio"`
	TurnoverRate float64 `json:"turnover_rate"`
	Swing        float64 `json:"swing"`
	UpNum        int     `json:"up_num"`
	DownNum      int     `json:"down_num"`
	LimitUpNum   int     `json:"limit_up_num"`
	LimitDownNum int     `json:"limit_down_num"`
	PE           string  `json:"pe"`
	PB           string  `json:"pb"`
	FloatMV      float64 `json:"float_mv"`
	TotalMV      float64 `json:"total_mv"`
	LuDays       int     `json:"lu_days"`
	Day3         float64 `json:"day3"`
	Day5         float64 `json:"day5"`
	Day10        float64 `json:"day10"`
	Day20        float64 `json:"day20"`
	Day60        float64 `json:"day60"`
	Mtd          float64 `json:"mtd"`
	Ytd          float64 `json:"ytd"`
	Year1        float64 `json:"year1"`
	NewHighLow20 string  `json:"new_high_low20"`
	NewHighLow60 string  `json:"new_high_low60"`
}

// StockSectorDailyBarTSList is a list of ts_daily rows.
type StockSectorDailyBarTSList []*StockSectorDailyBarTSItem

// SectorDailyBarTS returns the daily bars of the concept boards published by
// Tushare, the data starts on 2025-03-28 and is updated at 19:00 every day.
//
// API: ts_daily, see https://tushare.pro/document/2?doc_id=556.
// The API requires 6000 points and returns at most 3000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) SectorDailyBarTS(ctx context.Context, params *StockSectorDailyBarTSParams, opts ...*RequestOption) (StockSectorDailyBarTSList, error) {
	if params == nil {
		params = &StockSectorDailyBarTSParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockSectorDailyBarTSAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockSectorDailyBarTSList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
