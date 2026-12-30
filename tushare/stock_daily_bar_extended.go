package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the bak_daily response.
const (
	StockDailyBarExtendedFieldTSCode      = "ts_code"
	StockDailyBarExtendedFieldTradeDate   = "trade_date"
	StockDailyBarExtendedFieldName        = "name"
	StockDailyBarExtendedFieldPctChange   = "pct_change"
	StockDailyBarExtendedFieldClose       = "close"
	StockDailyBarExtendedFieldChange      = "change"
	StockDailyBarExtendedFieldOpen        = "open"
	StockDailyBarExtendedFieldHigh        = "high"
	StockDailyBarExtendedFieldLow         = "low"
	StockDailyBarExtendedFieldPreClose    = "pre_close"
	StockDailyBarExtendedFieldVolRatio    = "vol_ratio"
	StockDailyBarExtendedFieldTurnOver    = "turn_over"
	StockDailyBarExtendedFieldSwing       = "swing"
	StockDailyBarExtendedFieldVol         = "vol"
	StockDailyBarExtendedFieldAmount      = "amount"
	StockDailyBarExtendedFieldSelling     = "selling"
	StockDailyBarExtendedFieldBuying      = "buying"
	StockDailyBarExtendedFieldTotalShare  = "total_share"
	StockDailyBarExtendedFieldFloatShare  = "float_share"
	StockDailyBarExtendedFieldPE          = "pe"
	StockDailyBarExtendedFieldIndustry    = "industry"
	StockDailyBarExtendedFieldArea        = "area"
	StockDailyBarExtendedFieldFloatMV     = "float_mv"
	StockDailyBarExtendedFieldTotalMV     = "total_mv"
	StockDailyBarExtendedFieldAvgPrice    = "avg_price"
	StockDailyBarExtendedFieldStrength    = "strength"
	StockDailyBarExtendedFieldActivity    = "activity"
	StockDailyBarExtendedFieldAvgTurnover = "avg_turnover"
	StockDailyBarExtendedFieldAttack      = "attack"
	StockDailyBarExtendedFieldInterval3   = "interval_3"
	StockDailyBarExtendedFieldInterval6   = "interval_6"
)

// Values accepted by the bak_daily API.
var StockDailyBarExtendedFields = []string{
	StockDailyBarExtendedFieldTSCode,
	StockDailyBarExtendedFieldTradeDate,
	StockDailyBarExtendedFieldName,
	StockDailyBarExtendedFieldPctChange,
	StockDailyBarExtendedFieldClose,
	StockDailyBarExtendedFieldChange,
	StockDailyBarExtendedFieldOpen,
	StockDailyBarExtendedFieldHigh,
	StockDailyBarExtendedFieldLow,
	StockDailyBarExtendedFieldPreClose,
	StockDailyBarExtendedFieldVolRatio,
	StockDailyBarExtendedFieldTurnOver,
	StockDailyBarExtendedFieldSwing,
	StockDailyBarExtendedFieldVol,
	StockDailyBarExtendedFieldAmount,
	StockDailyBarExtendedFieldSelling,
	StockDailyBarExtendedFieldBuying,
	StockDailyBarExtendedFieldTotalShare,
	StockDailyBarExtendedFieldFloatShare,
	StockDailyBarExtendedFieldPE,
	StockDailyBarExtendedFieldIndustry,
	StockDailyBarExtendedFieldArea,
	StockDailyBarExtendedFieldFloatMV,
	StockDailyBarExtendedFieldTotalMV,
	StockDailyBarExtendedFieldAvgPrice,
	StockDailyBarExtendedFieldStrength,
	StockDailyBarExtendedFieldActivity,
	StockDailyBarExtendedFieldAvgTurnover,
	StockDailyBarExtendedFieldAttack,
	StockDailyBarExtendedFieldInterval3,
	StockDailyBarExtendedFieldInterval6,
}

// StockDailyBarExtendedAPIName is the name of the bak_daily API, it also keys
// the rate limit declared by the API in apiRateLimits.
const StockDailyBarExtendedAPIName = "bak_daily"

// stockDailyBarExtendedPageSize is the number of rows of a page, the API
// returns at most 7000 rows per call.
const stockDailyBarExtendedPageSize = 7000

// stockDailyBarExtendedMinDate is the first date the API has data for. The API
// documents that its data starts around the middle of 2017, so the dates
// before 20170101 cannot be fetched.
const stockDailyBarExtendedMinDate = "20170101"

// StockDailyBarExtendedParams holds the input parameters of the bak_daily API.
type StockDailyBarExtendedParams struct {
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

// validateDailyBarExtendedDate checks that a date parameter of the API is
// empty, a real date formatted as YYYYMMDD and not earlier than the first
// date the API has data for.
func validateDailyBarExtendedDate(name, value string) error {
	if err := validateDate(StockDailyBarExtendedAPIName, name, value); err != nil {
		return err
	}
	if value != "" && value < stockDailyBarExtendedMinDate {
		return fmt.Errorf("bak_daily: %s %q is earlier than %s", name, value, stockDailyBarExtendedMinDate)
	}

	return nil
}

// validate checks the parameters against the values accepted by the API.
func (p *StockDailyBarExtendedParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("bak_daily: invalid ts_code %q", p.TSCode)
	}
	if err := validateDailyBarExtendedDate("trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDailyBarExtendedDate("start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDailyBarExtendedDate("end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockDailyBarExtendedFields, field) {
			return fmt.Errorf("bak_daily: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyBarExtendedItem is one row of the bak_daily response.
type StockDailyBarExtendedItem struct {
	TSCode      string  `json:"ts_code"`
	TradeDate   string  `json:"trade_date"`
	Name        string  `json:"name"`
	PctChange   float64 `json:"pct_change"`
	Close       float64 `json:"close"`
	Change      float64 `json:"change"`
	Open        float64 `json:"open"`
	High        float64 `json:"high"`
	Low         float64 `json:"low"`
	PreClose    float64 `json:"pre_close"`
	VolRatio    float64 `json:"vol_ratio"`
	TurnOver    float64 `json:"turn_over"`
	Swing       float64 `json:"swing"`
	Vol         float64 `json:"vol"`
	Amount      float64 `json:"amount"`
	Selling     float64 `json:"selling"`
	Buying      float64 `json:"buying"`
	TotalShare  float64 `json:"total_share"`
	FloatShare  float64 `json:"float_share"`
	PE          float64 `json:"pe"`
	Industry    string  `json:"industry"`
	Area        string  `json:"area"`
	FloatMV     float64 `json:"float_mv"`
	TotalMV     float64 `json:"total_mv"`
	AvgPrice    float64 `json:"avg_price"`
	Strength    float64 `json:"strength"`
	Activity    float64 `json:"activity"`
	AvgTurnover float64 `json:"avg_turnover"`
	Attack      float64 `json:"attack"`
	Interval3   float64 `json:"interval_3"`
	Interval6   float64 `json:"interval_6"`
}

// StockDailyBarExtendedList is a list of bak_daily rows.
type StockDailyBarExtendedList []*StockDailyBarExtendedItem

// stockDailyBarExtendedRequestParams are the params of a bak_daily page.
type stockDailyBarExtendedRequestParams struct {
	*StockDailyBarExtendedParams
	page
}

// DailyBarExtended returns the alternative daily quotes of the stocks, with
// the indicators the daily quotes do not carry: the volume ratio, the inner
// and outer volume, the share capital and the market value. The parameters
// select the stocks and the trading days to fetch.
//
// API: bak_daily, see https://tushare.pro/document/2?doc_id=255.
// The API requires 5000 points and returns at most 7000 rows per call with no
// limit on the total, the range can be narrowed with start_date and end_date.
// It documents that its data starts around the middle of 2017, so the dates
// before 20170101 are rejected. The request is paginated with 7000 rows per
// page, and it documents no frequency limit, so every page falls back to the
// base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyBarExtended(ctx context.Context, params *StockDailyBarExtendedParams, opts ...*RequestOption) (StockDailyBarExtendedList, error) {
	if params == nil {
		params = &StockDailyBarExtendedParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName:  StockDailyBarExtendedAPIName,
		Params:   &stockDailyBarExtendedRequestParams{StockDailyBarExtendedParams: params},
		Fields:   strings.Join(params.Fields, ","),
		Paginate: true,
		PageSize: stockDailyBarExtendedPageSize,
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyBarExtendedList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
