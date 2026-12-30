package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the stock_st response.
const (
	StockSTFieldTSCode    = "ts_code"
	StockSTFieldName      = "name"
	StockSTFieldTradeDate = "trade_date"
	StockSTFieldType      = "type"
	StockSTFieldTypeName  = "type_name"
)

// Values accepted by the stock_st API.
var StockSTFields = []string{
	StockSTFieldTSCode,
	StockSTFieldName,
	StockSTFieldTradeDate,
	StockSTFieldType,
	StockSTFieldTypeName,
}

// StockSTAPIName is the name of the stock_st API, it also keys the rate limit
// declared by the API in apiRateLimits.
const StockSTAPIName = "stock_st"

// stockSTPageSize is the number of rows of a page, the API returns at most
// 1000 rows per call.
const stockSTPageSize = 1000

// stockSTMinDate is the first date the API has data for, earlier history
// cannot be fetched.
const stockSTMinDate = "20000101"

// StockSTParams holds the input parameters of the stock_st API.
type StockSTParams struct {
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

// validateSTDate checks that a date parameter of the API is empty, a real date
// formatted as YYYYMMDD and not earlier than the first date the API has data
// for.
func validateSTDate(name, value string) error {
	if err := validateDate(StockSTAPIName, name, value); err != nil {
		return err
	}
	if value != "" && value < stockSTMinDate {
		return fmt.Errorf("stock_st: %s %q is earlier than %s", name, value, stockSTMinDate)
	}

	return nil
}

// validate checks the parameters against the values accepted by the API.
func (p *StockSTParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("stock_st: invalid ts_code %q", p.TSCode)
	}
	if err := validateSTDate("trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateSTDate("start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateSTDate("end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockSTFields, field) {
			return fmt.Errorf("stock_st: unknown field %q", field)
		}
	}

	return nil
}

// StockSTItem is one row of the stock_st response.
type StockSTItem struct {
	TSCode    string `json:"ts_code"`
	Name      string `json:"name"`
	TradeDate string `json:"trade_date"`
	Type      string `json:"type"`
	TypeName  string `json:"type_name"`
}

// StockSTList is a list of stock_st rows.
type StockSTList []*StockSTItem

// stockSTRequestParams are the params of a stock_st page.
type stockSTRequestParams struct {
	*StockSTParams
	page
}

// ST returns the list of the ST stocks, the date parameters select the
// trading days to fetch.
//
// API: stock_st, see https://tushare.pro/document/2?doc_id=397.
// The API requires 3000 points, returns at most 1000 rows per call and has no
// data before 20000101, so the request is paginated with 1000 rows per page.
// It documents no frequency limit, every page falls back to the base rate
// limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) ST(ctx context.Context, params *StockSTParams, opts ...*RequestOption) (StockSTList, error) {
	if params == nil {
		params = &StockSTParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName:  StockSTAPIName,
		Params:   &stockSTRequestParams{StockSTParams: params},
		Fields:   strings.Join(params.Fields, ","),
		Paginate: true,
		PageSize: stockSTPageSize,
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockSTList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
