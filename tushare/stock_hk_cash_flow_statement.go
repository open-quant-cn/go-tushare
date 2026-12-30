package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the hk_cashflow response.
const (
	HKCashFlowStatementFieldTSCode   = "ts_code"
	HKCashFlowStatementFieldEndDate  = "end_date"
	HKCashFlowStatementFieldName     = "name"
	HKCashFlowStatementFieldIndName  = "ind_name"
	HKCashFlowStatementFieldIndValue = "ind_value"
)

// Values accepted by the hk_cashflow API.
var (
	hkCashFlowStatementFields = []string{
		HKCashFlowStatementFieldTSCode,
		HKCashFlowStatementFieldEndDate,
		HKCashFlowStatementFieldName,
		HKCashFlowStatementFieldIndName,
		HKCashFlowStatementFieldIndValue,
	}
)

// hkCashFlowStatementAPIName is the name of the hk_cashflow API, it also keys the
// rate limit declared by the API in apiRateLimits.
const hkCashFlowStatementAPIName = "hk_cashflow"

// HKCashFlowStatementParams holds the input parameters of the hk_cashflow
// API. TSCode is required.
type HKCashFlowStatementParams struct {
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
func (p *HKCashFlowStatementParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("hk_cashflow: ts_code is required")
	}
	if err := validateDate(hkCashFlowStatementAPIName, "period", p.Period); err != nil {
		return err
	}
	if err := validateDate(hkCashFlowStatementAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(hkCashFlowStatementAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(hkCashFlowStatementFields, field) {
			return fmt.Errorf("hk_cashflow: unknown field %q", field)
		}
	}

	return nil
}

// HKCashFlowStatementItem is one row of the hk_cashflow response.
type HKCashFlowStatementItem struct {
	TSCode   string  `json:"ts_code"`
	EndDate  string  `json:"end_date"`
	Name     string  `json:"name"`
	IndName  string  `json:"ind_name"`
	IndValue float64 `json:"ind_value"`
}

// HKCashFlowStatementList is a list of hk_cashflow rows.
type HKCashFlowStatementList []*HKCashFlowStatementItem

// HKCashFlowStatement returns the cash flow statement items of a Hong Kong
// stock.
//
// API: hk_cashflow, see https://tushare.pro/document/2?doc_id=391.
// The API requires a separately granted permission and documents no row
// limit. It documents no limit and offset, so the request is not paginated.
// It documents no frequency limit, so it falls back to the base rate limit of
// the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) HKCashFlowStatement(ctx context.Context, params *HKCashFlowStatementParams, opts ...*RequestOption) (HKCashFlowStatementList, error) {
	if params == nil {
		params = &HKCashFlowStatementParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: hkCashFlowStatementAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(HKCashFlowStatementList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
