package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the limit_step response.
const (
	StockDailyPriceLimitUpLadderFieldTSCode    = "ts_code"
	StockDailyPriceLimitUpLadderFieldName      = "name"
	StockDailyPriceLimitUpLadderFieldTradeDate = "trade_date"
	StockDailyPriceLimitUpLadderFieldNums      = "nums"
)

// Values accepted by the limit_step API.
var StockDailyPriceLimitUpLadderFields = []string{
	StockDailyPriceLimitUpLadderFieldTSCode,
	StockDailyPriceLimitUpLadderFieldName,
	StockDailyPriceLimitUpLadderFieldTradeDate,
	StockDailyPriceLimitUpLadderFieldNums,
}

// StockDailyPriceLimitUpLadderAPIName is the name of the limit_step API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockDailyPriceLimitUpLadderAPIName = "limit_step"

// StockDailyPriceLimitUpLadderParams holds the input parameters of the limit_step API.
// Every parameter is optional.
type StockDailyPriceLimitUpLadderParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Nums selects the streak lengths, several lengths separated by commas, for example "2,3".
	Nums string `json:"nums,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockDailyPriceLimitUpLadderParams) validate() error {
	if err := validateDate(StockDailyPriceLimitUpLadderAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("limit_step: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(StockDailyPriceLimitUpLadderAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockDailyPriceLimitUpLadderAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockDailyPriceLimitUpLadderFields, field) {
			return fmt.Errorf("limit_step: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyPriceLimitUpLadderItem is one row of the limit_step response.
type StockDailyPriceLimitUpLadderItem struct {
	TSCode    string `json:"ts_code"`
	Name      string `json:"name"`
	TradeDate string `json:"trade_date"`
	Nums      string `json:"nums"`
}

// StockDailyPriceLimitUpLadderList is a list of limit_step rows.
type StockDailyPriceLimitUpLadderList []*StockDailyPriceLimitUpLadderItem

// DailyPriceLimitUpLadder returns the stocks that reached a new limit up
// streak every day, the data starts on 2023-11-13.
//
// API: limit_step, see https://tushare.pro/document/2?doc_id=356.
// The API requires 8000 points, which allows 500 requests per minute and no
// limit on the total, declared in apiRateLimits. It returns at most 2000 rows
// per request. It documents no limit and offset, so the request is not
// paginated.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyPriceLimitUpLadder(ctx context.Context, params *StockDailyPriceLimitUpLadderParams, opts ...*RequestOption) (StockDailyPriceLimitUpLadderList, error) {
	if params == nil {
		params = &StockDailyPriceLimitUpLadderParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockDailyPriceLimitUpLadderAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyPriceLimitUpLadderList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
