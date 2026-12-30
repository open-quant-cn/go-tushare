package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the hk_income response.
const (
	HKIncomeStatementFieldTSCode   = "ts_code"
	HKIncomeStatementFieldEndDate  = "end_date"
	HKIncomeStatementFieldName     = "name"
	HKIncomeStatementFieldIndName  = "ind_name"
	HKIncomeStatementFieldIndValue = "ind_value"
)

// Values accepted by the hk_income API.
var (
	HkIncomeStatementFields = []string{
		HKIncomeStatementFieldTSCode,
		HKIncomeStatementFieldEndDate,
		HKIncomeStatementFieldName,
		HKIncomeStatementFieldIndName,
		HKIncomeStatementFieldIndValue,
	}
)

// HkIncomeStatementAPIName is the name of the hk_income API, it also keys the
// rate limit declared by the API in apiRateLimits.
const HkIncomeStatementAPIName = "hk_income"

// HKIncomeStatementParams holds the input parameters of the hk_income API.
// TSCode is required.
type HKIncomeStatementParams struct {
	// TSCode is the TS code of the Hong Kong stock.
	TSCode string `json:"ts_code,omitempty"`
	// Period is the report period, formatted as YYYYMMDD.
	Period string `json:"period,omitempty"`
	// IndName filters the returned items by name.
	IndName string `json:"ind_name,omitempty"`
	// StartDate is the first report period of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last report period of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *HKIncomeStatementParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("hk_income: ts_code is required")
	}
	if err := validateDate(HkIncomeStatementAPIName, "period", p.Period); err != nil {
		return err
	}
	if err := validateDate(HkIncomeStatementAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(HkIncomeStatementAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(HkIncomeStatementFields, field) {
			return fmt.Errorf("hk_income: unknown field %q", field)
		}
	}

	return nil
}

// HKIncomeStatementItem is one row of the hk_income response.
type HKIncomeStatementItem struct {
	TSCode   string  `json:"ts_code"`
	EndDate  string  `json:"end_date"`
	Name     string  `json:"name"`
	IndName  string  `json:"ind_name"`
	IndValue float64 `json:"ind_value"`
}

// HKIncomeStatementList is a list of hk_income rows.
type HKIncomeStatementList []*HKIncomeStatementItem

// HKIncomeStatement returns the income statement items of a Hong Kong stock.
//
// API: hk_income, see https://tushare.pro/document/2?doc_id=389.
// The API requires a separately granted permission and documents no row
// limit. It documents no limit and offset, so the request is not paginated.
// It documents no frequency limit, so it falls back to the base rate limit of
// the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) HKIncomeStatement(ctx context.Context, params *HKIncomeStatementParams, opts ...*RequestOption) (HKIncomeStatementList, error) {
	if params == nil {
		params = &HKIncomeStatementParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: HkIncomeStatementAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(HKIncomeStatementList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
