package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the hk_balancesheet response.
const (
	HKBalanceSheetFieldTSCode   = "ts_code"
	HKBalanceSheetFieldName     = "name"
	HKBalanceSheetFieldEndDate  = "end_date"
	HKBalanceSheetFieldIndName  = "ind_name"
	HKBalanceSheetFieldIndValue = "ind_value"
)

// Values accepted by the hk_balancesheet API.
var (
	hkBalanceSheetFields = []string{
		HKBalanceSheetFieldTSCode,
		HKBalanceSheetFieldName,
		HKBalanceSheetFieldEndDate,
		HKBalanceSheetFieldIndName,
		HKBalanceSheetFieldIndValue,
	}
)

// hkBalanceSheetAPIName is the name of the hk_balancesheet API, it also keys the
// rate limit declared by the API in apiRateLimits.
const hkBalanceSheetAPIName = "hk_balancesheet"

// HKBalanceSheetParams holds the input parameters of the hk_balancesheet API.
// TSCode is required.
type HKBalanceSheetParams struct {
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
func (p *HKBalanceSheetParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("hk_balancesheet: ts_code is required")
	}
	if err := validateDate(hkBalanceSheetAPIName, "period", p.Period); err != nil {
		return err
	}
	if err := validateDate(hkBalanceSheetAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(hkBalanceSheetAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(hkBalanceSheetFields, field) {
			return fmt.Errorf("hk_balancesheet: unknown field %q", field)
		}
	}

	return nil
}

// HKBalanceSheetItem is one row of the hk_balancesheet response.
type HKBalanceSheetItem struct {
	TSCode   string  `json:"ts_code"`
	Name     string  `json:"name"`
	EndDate  string  `json:"end_date"`
	IndName  string  `json:"ind_name"`
	IndValue float64 `json:"ind_value"`
}

// HKBalanceSheetList is a list of hk_balancesheet rows.
type HKBalanceSheetList []*HKBalanceSheetItem

// HKBalanceSheet returns the balance sheet items of a Hong Kong stock.
//
// API: hk_balancesheet, see https://tushare.pro/document/2?doc_id=390.
// The API requires a separately granted permission and documents no row
// limit. It documents no limit and offset, so the request is not paginated.
// It documents no frequency limit, so it falls back to the base rate limit of
// the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) HKBalanceSheet(ctx context.Context, params *HKBalanceSheetParams, opts ...*RequestOption) (HKBalanceSheetList, error) {
	if params == nil {
		params = &HKBalanceSheetParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: hkBalanceSheetAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(HKBalanceSheetList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
