package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the daily response.
const (
	StockDailyBarFieldTSCode    = "ts_code"
	StockDailyBarFieldTradeDate = "trade_date"
	StockDailyBarFieldOpen      = "open"
	StockDailyBarFieldHigh      = "high"
	StockDailyBarFieldLow       = "low"
	StockDailyBarFieldClose     = "close"
	StockDailyBarFieldPreClose  = "pre_close"
	StockDailyBarFieldChange    = "change"
	StockDailyBarFieldPctChg    = "pct_chg"
	StockDailyBarFieldVol       = "vol"
	StockDailyBarFieldAmount    = "amount"
	StockDailyBarFieldAHVol     = "ah_vol"
	StockDailyBarFieldAHAmount  = "ah_amount"
)

// Values accepted by the daily API.
var stockDailyBarFields = []string{
	StockDailyBarFieldTSCode,
	StockDailyBarFieldTradeDate,
	StockDailyBarFieldOpen,
	StockDailyBarFieldHigh,
	StockDailyBarFieldLow,
	StockDailyBarFieldClose,
	StockDailyBarFieldPreClose,
	StockDailyBarFieldChange,
	StockDailyBarFieldPctChg,
	StockDailyBarFieldVol,
	StockDailyBarFieldAmount,
	StockDailyBarFieldAHVol,
	StockDailyBarFieldAHAmount,
}

// stockDailyBarAPIName is the name of the daily API, it also keys the rate
// limit declared by the API in apiRateLimits.
const stockDailyBarAPIName = "daily"

// StockDailyBarParams holds the input parameters of the daily API.
type StockDailyBarParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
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
func (p *StockDailyBarParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("daily: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(stockDailyBarAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(stockDailyBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockDailyBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockDailyBarFields, field) {
			return fmt.Errorf("daily: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyBarItem is one row of the daily response.
type StockDailyBarItem struct {
	TSCode    string  `json:"ts_code"`
	TradeDate string  `json:"trade_date"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	PreClose  float64 `json:"pre_close"`
	Change    float64 `json:"change"`
	PctChg    float64 `json:"pct_chg"`
	Vol       float64 `json:"vol"`
	Amount    float64 `json:"amount"`
	AHVol     float64 `json:"ah_vol"`
	AHAmount  float64 `json:"ah_amount"`
}

// StockDailyBarList is a list of daily rows.
type StockDailyBarList []*StockDailyBarItem

// DailyBar returns the unadjusted daily quotes of the stocks, the trading days
// of a suspension are not covered. The parameters select the stocks and the
// trading days to fetch.
//
// API: daily, see https://tushare.pro/document/2?doc_id=27.
// The API requires 120 points and returns at most 6000 rows per call, which
// covers the whole history of a single stock. It documents no limit and offset,
// so the request is not paginated: the quotes of the whole market are fetched
// by calling it once per trade_date, as the API documentation recommends. It
// allows 50 requests per minute, declared in apiRateLimits, an account with
// 5000 points raises it to 500, selected with WithPoints or with the rate
// limit option of a request.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyBar(ctx context.Context, params *StockDailyBarParams, opts ...*RequestOption) (StockDailyBarList, error) {
	if params == nil {
		params = &StockDailyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockDailyBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
