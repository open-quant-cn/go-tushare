package tushare

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// StockHSGTType is the connection type of a stock in the Shanghai-Hong Kong
// or Shenzhen-Hong Kong Stock Connect.
type StockHSGTType string

const (
	// StockHSGTTypeHKSZ is the Shenzhen Stock Connect, Hong Kong to Shenzhen.
	StockHSGTTypeHKSZ StockHSGTType = "HK_SZ"
	// StockHSGTTypeSZHK is the Southbound Stock Connect, Shenzhen to Hong Kong.
	StockHSGTTypeSZHK StockHSGTType = "SZ_HK"
	// StockHSGTTypeHKSH is the Shanghai Stock Connect, Hong Kong to Shanghai.
	StockHSGTTypeHKSH StockHSGTType = "HK_SH"
	// StockHSGTTypeSHHK is the Southbound Stock Connect, Shanghai to Hong Kong.
	StockHSGTTypeSHHK StockHSGTType = "SH_HK"
)

// Fields of the stock_hsgt response.
const (
	StockHSGTFieldTSCode    = "ts_code"
	StockHSGTFieldTradeDate = "trade_date"
	StockHSGTFieldType      = "type"
	StockHSGTFieldName      = "name"
	StockHSGTFieldTypeName  = "type_name"
)

// Values accepted by the stock_hsgt API.
var (
	StockHSGTTypes = []StockHSGTType{
		StockHSGTTypeHKSZ,
		StockHSGTTypeSZHK,
		StockHSGTTypeHKSH,
		StockHSGTTypeSHHK,
	}
	StockHSGTFields = []string{
		StockHSGTFieldTSCode,
		StockHSGTFieldTradeDate,
		StockHSGTFieldType,
		StockHSGTFieldName,
		StockHSGTFieldTypeName,
	}

	// stockHSGTTsCodePattern matches one TS stock code, four to six digits
	// followed by the .SH, .SZ, .BJ or .HK suffix, or several codes separated
	// by commas. The API covers the Hong Kong stocks of the Stock Connect, so
	// it accepts more suffixes than the other stock APIs.
	stockHSGTTsCodePattern = regexp.MustCompile(`^\d{4,6}\.(SH|SZ|BJ|HK)(,\d{4,6}\.(SH|SZ|BJ|HK))*$`)
)

// StockHSGTAPIName is the name of the stock_hsgt API, it also keys the rate
// limit declared by the API in apiRateLimits.
const StockHSGTAPIName = "stock_hsgt"

// stockHSGTPageSize is the number of rows of a page, the API returns at most
// 2000 rows per call.
const stockHSGTPageSize = 2000

// stockHSGTMinDate is the first date the API has data for, earlier history
// cannot be fetched.
const stockHSGTMinDate = "20250812"

// StockHSGTParams holds the input parameters of the stock_hsgt API.
type StockHSGTParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// Type is the connection type, the API requires it.
	Type StockHSGTType `json:"type,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validateHSGTDate checks that a date parameter of the API is empty, a real
// date formatted as YYYYMMDD and not earlier than the first date the API has
// data for.
func validateHSGTDate(name, value string) error {
	if err := validateDate(StockHSGTAPIName, name, value); err != nil {
		return err
	}
	if value != "" && value < stockHSGTMinDate {
		return fmt.Errorf("stock_hsgt: %s %q is earlier than %s", name, value, stockHSGTMinDate)
	}

	return nil
}

// validate checks the parameters against the values accepted by the API.
func (p *StockHSGTParams) validate() error {
	if p.TSCode != "" && !stockHSGTTsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("stock_hsgt: invalid ts_code %q", p.TSCode)
	}
	if p.Type == "" {
		return fmt.Errorf("stock_hsgt: type is required")
	}
	if !slices.Contains(StockHSGTTypes, p.Type) {
		return fmt.Errorf("stock_hsgt: invalid type %q", p.Type)
	}
	if err := validateHSGTDate("trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateHSGTDate("start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateHSGTDate("end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockHSGTFields, field) {
			return fmt.Errorf("stock_hsgt: unknown field %q", field)
		}
	}

	return nil
}

// StockHSGTItem is one row of the stock_hsgt response.
type StockHSGTItem struct {
	TSCode    string        `json:"ts_code"`
	TradeDate string        `json:"trade_date"`
	Type      StockHSGTType `json:"type"`
	Name      string        `json:"name"`
	TypeName  string        `json:"type_name"`
}

// StockHSGTList is a list of stock_hsgt rows.
type StockHSGTList []*StockHSGTItem

// stockHSGTRequestParams are the params of a stock_hsgt page.
type stockHSGTRequestParams struct {
	*StockHSGTParams
	page
}

// HSGT returns the list of the stocks of the Shanghai-Hong Kong and
// Shenzhen-Hong Kong Stock Connect, the connection type is required.
//
// API: stock_hsgt, see https://tushare.pro/document/2?doc_id=398.
// The API requires 3000 points, returns at most 2000 rows per call and has no
// data before 20250812, so the request is paginated with 2000 rows per page.
// It documents no frequency limit, every page falls back to the base rate
// limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) HSGT(ctx context.Context, params *StockHSGTParams, opts ...*RequestOption) (StockHSGTList, error) {
	if params == nil {
		params = &StockHSGTParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName:  StockHSGTAPIName,
		Params:   &stockHSGTRequestParams{StockHSGTParams: params},
		Fields:   strings.Join(params.Fields, ","),
		Paginate: true,
		PageSize: stockHSGTPageSize,
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockHSGTList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
