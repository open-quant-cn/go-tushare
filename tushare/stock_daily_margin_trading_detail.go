package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the margin_detail response.
const (
	StockDailyMarginTradingDetailFieldTradeDate = "trade_date"
	StockDailyMarginTradingDetailFieldTSCode    = "ts_code"
	StockDailyMarginTradingDetailFieldName      = "name"
	StockDailyMarginTradingDetailFieldRzye      = "rzye"
	StockDailyMarginTradingDetailFieldRqye      = "rqye"
	StockDailyMarginTradingDetailFieldRzmre     = "rzmre"
	StockDailyMarginTradingDetailFieldRqyl      = "rqyl"
	StockDailyMarginTradingDetailFieldRzche     = "rzche"
	StockDailyMarginTradingDetailFieldRqchl     = "rqchl"
	StockDailyMarginTradingDetailFieldRqmcl     = "rqmcl"
	StockDailyMarginTradingDetailFieldRzrqye    = "rzrqye"
)

// Values accepted by the margin_detail API.
var StockDailyMarginTradingDetailFields = []string{
	StockDailyMarginTradingDetailFieldTradeDate,
	StockDailyMarginTradingDetailFieldTSCode,
	StockDailyMarginTradingDetailFieldName,
	StockDailyMarginTradingDetailFieldRzye,
	StockDailyMarginTradingDetailFieldRqye,
	StockDailyMarginTradingDetailFieldRzmre,
	StockDailyMarginTradingDetailFieldRqyl,
	StockDailyMarginTradingDetailFieldRzche,
	StockDailyMarginTradingDetailFieldRqchl,
	StockDailyMarginTradingDetailFieldRqmcl,
	StockDailyMarginTradingDetailFieldRzrqye,
}

// StockDailyMarginTradingDetailAPIName is the name of the margin_detail API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockDailyMarginTradingDetailAPIName = "margin_detail"

// StockDailyMarginTradingDetailParams holds the input parameters of the margin_detail API.
// Every parameter is optional.
type StockDailyMarginTradingDetailParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockDailyMarginTradingDetailParams) validate() error {
	if err := validateDate(StockDailyMarginTradingDetailAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("margin_detail: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(StockDailyMarginTradingDetailAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockDailyMarginTradingDetailAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockDailyMarginTradingDetailFields, field) {
			return fmt.Errorf("margin_detail: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyMarginTradingDetailItem is one row of the margin_detail response.
type StockDailyMarginTradingDetailItem struct {
	TradeDate string  `json:"trade_date"`
	TSCode    string  `json:"ts_code"`
	Name      string  `json:"name"`
	Rzye      float64 `json:"rzye"`
	Rqye      float64 `json:"rqye"`
	Rzmre     float64 `json:"rzmre"`
	Rqyl      float64 `json:"rqyl"`
	Rzche     float64 `json:"rzche"`
	Rqchl     float64 `json:"rqchl"`
	Rqmcl     float64 `json:"rqmcl"`
	Rzrqye    float64 `json:"rzrqye"`
}

// StockDailyMarginTradingDetailList is a list of margin_detail rows.
type StockDailyMarginTradingDetailList []*StockDailyMarginTradingDetailItem

// DailyMarginTradingDetail returns the daily margin trading details of the
// stocks of the Shanghai and the Shenzhen exchanges, the data of the
// previous trading day is updated around 8:30 every morning.
//
// API: margin_detail, see https://tushare.pro/document/2?doc_id=59.
// The API requires 2000 points and returns at most 6000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyMarginTradingDetail(ctx context.Context, params *StockDailyMarginTradingDetailParams, opts ...*RequestOption) (StockDailyMarginTradingDetailList, error) {
	if params == nil {
		params = &StockDailyMarginTradingDetailParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockDailyMarginTradingDetailAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyMarginTradingDetailList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
