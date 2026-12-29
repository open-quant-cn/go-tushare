package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the tdx_daily response.
const (
	StockSectorDailyBarTDXFieldTSCode       = "ts_code"
	StockSectorDailyBarTDXFieldTradeDate    = "trade_date"
	StockSectorDailyBarTDXFieldClose        = "close"
	StockSectorDailyBarTDXFieldOpen         = "open"
	StockSectorDailyBarTDXFieldHigh         = "high"
	StockSectorDailyBarTDXFieldLow          = "low"
	StockSectorDailyBarTDXFieldPreClose     = "pre_close"
	StockSectorDailyBarTDXFieldChange       = "change"
	StockSectorDailyBarTDXFieldPctChange    = "pct_change"
	StockSectorDailyBarTDXFieldVol          = "vol"
	StockSectorDailyBarTDXFieldAmount       = "amount"
	StockSectorDailyBarTDXFieldRise         = "rise"
	StockSectorDailyBarTDXFieldVolRatio     = "vol_ratio"
	StockSectorDailyBarTDXFieldTurnoverRate = "turnover_rate"
	StockSectorDailyBarTDXFieldSwing        = "swing"
	StockSectorDailyBarTDXFieldUpNum        = "up_num"
	StockSectorDailyBarTDXFieldDownNum      = "down_num"
	StockSectorDailyBarTDXFieldLimitUpNum   = "limit_up_num"
	StockSectorDailyBarTDXFieldLimitDownNum = "limit_down_num"
	StockSectorDailyBarTDXFieldLuDays       = "lu_days"
	StockSectorDailyBarTDXFieldDay3         = "3day"
	StockSectorDailyBarTDXFieldDay5         = "5day"
	StockSectorDailyBarTDXFieldDay10        = "10day"
	StockSectorDailyBarTDXFieldDay20        = "20day"
	StockSectorDailyBarTDXFieldDay60        = "60day"
	StockSectorDailyBarTDXFieldMtd          = "mtd"
	StockSectorDailyBarTDXFieldYtd          = "ytd"
	StockSectorDailyBarTDXFieldYear1        = "1year"
	StockSectorDailyBarTDXFieldPE           = "pe"
	StockSectorDailyBarTDXFieldPB           = "pb"
	StockSectorDailyBarTDXFieldFloatMV      = "float_mv"
	StockSectorDailyBarTDXFieldAbTotalMV    = "ab_total_mv"
	StockSectorDailyBarTDXFieldFloatShare   = "float_share"
	StockSectorDailyBarTDXFieldTotalShare   = "total_share"
	StockSectorDailyBarTDXFieldBmBuyNet     = "bm_buy_net"
	StockSectorDailyBarTDXFieldBmBuyRatio   = "bm_buy_ratio"
	StockSectorDailyBarTDXFieldBmNet        = "bm_net"
	StockSectorDailyBarTDXFieldBmRatio      = "bm_ratio"
)

// Values accepted by the tdx_daily API.
var stockSectorDailyBarTDXFields = []string{
	StockSectorDailyBarTDXFieldTSCode,
	StockSectorDailyBarTDXFieldTradeDate,
	StockSectorDailyBarTDXFieldClose,
	StockSectorDailyBarTDXFieldOpen,
	StockSectorDailyBarTDXFieldHigh,
	StockSectorDailyBarTDXFieldLow,
	StockSectorDailyBarTDXFieldPreClose,
	StockSectorDailyBarTDXFieldChange,
	StockSectorDailyBarTDXFieldPctChange,
	StockSectorDailyBarTDXFieldVol,
	StockSectorDailyBarTDXFieldAmount,
	StockSectorDailyBarTDXFieldRise,
	StockSectorDailyBarTDXFieldVolRatio,
	StockSectorDailyBarTDXFieldTurnoverRate,
	StockSectorDailyBarTDXFieldSwing,
	StockSectorDailyBarTDXFieldUpNum,
	StockSectorDailyBarTDXFieldDownNum,
	StockSectorDailyBarTDXFieldLimitUpNum,
	StockSectorDailyBarTDXFieldLimitDownNum,
	StockSectorDailyBarTDXFieldLuDays,
	StockSectorDailyBarTDXFieldDay3,
	StockSectorDailyBarTDXFieldDay5,
	StockSectorDailyBarTDXFieldDay10,
	StockSectorDailyBarTDXFieldDay20,
	StockSectorDailyBarTDXFieldDay60,
	StockSectorDailyBarTDXFieldMtd,
	StockSectorDailyBarTDXFieldYtd,
	StockSectorDailyBarTDXFieldYear1,
	StockSectorDailyBarTDXFieldPE,
	StockSectorDailyBarTDXFieldPB,
	StockSectorDailyBarTDXFieldFloatMV,
	StockSectorDailyBarTDXFieldAbTotalMV,
	StockSectorDailyBarTDXFieldFloatShare,
	StockSectorDailyBarTDXFieldTotalShare,
	StockSectorDailyBarTDXFieldBmBuyNet,
	StockSectorDailyBarTDXFieldBmBuyRatio,
	StockSectorDailyBarTDXFieldBmNet,
	StockSectorDailyBarTDXFieldBmRatio,
}

// stockSectorDailyBarTDXAPIName is the name of the tdx_daily API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockSectorDailyBarTDXAPIName = "tdx_daily"

// StockSectorDailyBarTDXParams holds the input parameters of the tdx_daily API.
// Every parameter is optional.
type StockSectorDailyBarTDXParams struct {
	// TSCode is the code of the board, the API documents the xxxxxx.TDX format, so it is sent as is.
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
func (p *StockSectorDailyBarTDXParams) validate() error {
	if err := validateDate(stockSectorDailyBarTDXAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(stockSectorDailyBarTDXAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockSectorDailyBarTDXAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockSectorDailyBarTDXFields, field) {
			return fmt.Errorf("tdx_daily: unknown field %q", field)
		}
	}

	return nil
}

// StockSectorDailyBarTDXItem is one row of the tdx_daily response.
type StockSectorDailyBarTDXItem struct {
	TSCode       string  `json:"ts_code"`
	TradeDate    string  `json:"trade_date"`
	Close        float64 `json:"close"`
	Open         float64 `json:"open"`
	High         float64 `json:"high"`
	Low          float64 `json:"low"`
	PreClose     float64 `json:"pre_close"`
	Change       float64 `json:"change"`
	PctChange    float64 `json:"pct_change"`
	Vol          float64 `json:"vol"`
	Amount       float64 `json:"amount"`
	Rise         string  `json:"rise"`
	VolRatio     float64 `json:"vol_ratio"`
	TurnoverRate float64 `json:"turnover_rate"`
	Swing        float64 `json:"swing"`
	UpNum        int     `json:"up_num"`
	DownNum      int     `json:"down_num"`
	LimitUpNum   int     `json:"limit_up_num"`
	LimitDownNum int     `json:"limit_down_num"`
	LuDays       int     `json:"lu_days"`
	Day3         float64 `json:"3day"`
	Day5         float64 `json:"5day"`
	Day10        float64 `json:"10day"`
	Day20        float64 `json:"20day"`
	Day60        float64 `json:"60day"`
	Mtd          float64 `json:"mtd"`
	Ytd          float64 `json:"ytd"`
	Year1        float64 `json:"1year"`
	PE           string  `json:"pe"`
	PB           string  `json:"pb"`
	FloatMV      float64 `json:"float_mv"`
	AbTotalMV    float64 `json:"ab_total_mv"`
	FloatShare   float64 `json:"float_share"`
	TotalShare   float64 `json:"total_share"`
	BmBuyNet     float64 `json:"bm_buy_net"`
	BmBuyRatio   float64 `json:"bm_buy_ratio"`
	BmNet        float64 `json:"bm_net"`
	BmRatio      float64 `json:"bm_ratio"`
}

// StockSectorDailyBarTDXList is a list of tdx_daily rows.
type StockSectorDailyBarTDXList []*StockSectorDailyBarTDXItem

// SectorDailyBarTDX returns the daily bars of the boards of Tongdaxin,
// including the turnover and the valuation of every board.
//
// API: tdx_daily, see https://tushare.pro/document/2?doc_id=378.
// The API requires 6000 points and returns at most 3000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) SectorDailyBarTDX(ctx context.Context, params *StockSectorDailyBarTDXParams, opts ...*RequestOption) (StockSectorDailyBarTDXList, error) {
	if params == nil {
		params = &StockSectorDailyBarTDXParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockSectorDailyBarTDXAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockSectorDailyBarTDXList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
