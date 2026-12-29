package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the limit_cpt_list response.
const (
	StockDailyPriceLimitUpSectorListFieldTSCode    = "ts_code"
	StockDailyPriceLimitUpSectorListFieldName      = "name"
	StockDailyPriceLimitUpSectorListFieldTradeDate = "trade_date"
	StockDailyPriceLimitUpSectorListFieldDays      = "days"
	StockDailyPriceLimitUpSectorListFieldUpStat    = "up_stat"
	StockDailyPriceLimitUpSectorListFieldConsNums  = "cons_nums"
	StockDailyPriceLimitUpSectorListFieldUpNums    = "up_nums"
	StockDailyPriceLimitUpSectorListFieldPctChg    = "pct_chg"
	StockDailyPriceLimitUpSectorListFieldRank      = "rank"
)

// Values accepted by the limit_cpt_list API.
var stockDailyPriceLimitUpSectorListFields = []string{
	StockDailyPriceLimitUpSectorListFieldTSCode,
	StockDailyPriceLimitUpSectorListFieldName,
	StockDailyPriceLimitUpSectorListFieldTradeDate,
	StockDailyPriceLimitUpSectorListFieldDays,
	StockDailyPriceLimitUpSectorListFieldUpStat,
	StockDailyPriceLimitUpSectorListFieldConsNums,
	StockDailyPriceLimitUpSectorListFieldUpNums,
	StockDailyPriceLimitUpSectorListFieldPctChg,
	StockDailyPriceLimitUpSectorListFieldRank,
}

// stockDailyPriceLimitUpSectorListAPIName is the name of the limit_cpt_list API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockDailyPriceLimitUpSectorListAPIName = "limit_cpt_list"

// StockDailyPriceLimitUpSectorListParams holds the input parameters of the limit_cpt_list API.
// Every parameter is optional.
type StockDailyPriceLimitUpSectorListParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// TSCode is the code of the board, the API does not document its format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockDailyPriceLimitUpSectorListParams) validate() error {
	if err := validateDate(stockDailyPriceLimitUpSectorListAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(stockDailyPriceLimitUpSectorListAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockDailyPriceLimitUpSectorListAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockDailyPriceLimitUpSectorListFields, field) {
			return fmt.Errorf("limit_cpt_list: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyPriceLimitUpSectorListItem is one row of the limit_cpt_list response.
type StockDailyPriceLimitUpSectorListItem struct {
	TSCode    string  `json:"ts_code"`
	Name      string  `json:"name"`
	TradeDate string  `json:"trade_date"`
	Days      int     `json:"days"`
	UpStat    string  `json:"up_stat"`
	ConsNums  int     `json:"cons_nums"`
	UpNums    int     `json:"up_nums"`
	PctChg    float64 `json:"pct_chg"`
	Rank      string  `json:"rank"`
}

// StockDailyPriceLimitUpSectorListList is a list of limit_cpt_list rows.
type StockDailyPriceLimitUpSectorListList []*StockDailyPriceLimitUpSectorListItem

// DailyPriceLimitUpSectorList returns the concept boards with the most and the
// strongest limit up stocks every day.
//
// API: limit_cpt_list, see https://tushare.pro/document/2?doc_id=357.
// The API requires 8000 points, which allows 500 requests per minute and no
// limit on the total, declared in apiRateLimits. It returns at most 2000 rows
// per request. It documents no limit and offset, so the request is not
// paginated.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyPriceLimitUpSectorList(ctx context.Context, params *StockDailyPriceLimitUpSectorListParams, opts ...*RequestOption) (StockDailyPriceLimitUpSectorListList, error) {
	if params == nil {
		params = &StockDailyPriceLimitUpSectorListParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockDailyPriceLimitUpSectorListAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyPriceLimitUpSectorListList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
