package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the disclosure_date response.
const (
	StockFinancialDisclosureScheduleFieldTSCode     = "ts_code"
	StockFinancialDisclosureScheduleFieldAnnDate    = "ann_date"
	StockFinancialDisclosureScheduleFieldEndDate    = "end_date"
	StockFinancialDisclosureScheduleFieldPreDate    = "pre_date"
	StockFinancialDisclosureScheduleFieldActualDate = "actual_date"
	StockFinancialDisclosureScheduleFieldModifyDate = "modify_date"
)

// Values accepted by the disclosure_date API.
var StockFinancialDisclosureScheduleFields = []string{
	StockFinancialDisclosureScheduleFieldTSCode,
	StockFinancialDisclosureScheduleFieldAnnDate,
	StockFinancialDisclosureScheduleFieldEndDate,
	StockFinancialDisclosureScheduleFieldPreDate,
	StockFinancialDisclosureScheduleFieldActualDate,
	StockFinancialDisclosureScheduleFieldModifyDate,
}

// StockFinancialDisclosureScheduleAPIName is the name of the disclosure_date API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockFinancialDisclosureScheduleAPIName = "disclosure_date"

// StockFinancialDisclosureScheduleParams holds the input parameters of the disclosure_date API.
// Every parameter is optional.
type StockFinancialDisclosureScheduleParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// EndDate is the report period, the last day of a quarter, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// PreDate is the planned disclosure date, formatted as YYYYMMDD.
	PreDate string `json:"pre_date,omitempty"`
	// AnnDate is the latest disclosure announcement date, formatted as YYYYMMDD.
	AnnDate string `json:"ann_date,omitempty"`
	// ActualDate is the actual disclosure date, formatted as YYYYMMDD.
	ActualDate string `json:"actual_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockFinancialDisclosureScheduleParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("disclosure_date: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(StockFinancialDisclosureScheduleAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if err := validateDate(StockFinancialDisclosureScheduleAPIName, "pre_date", p.PreDate); err != nil {
		return err
	}
	if err := validateDate(StockFinancialDisclosureScheduleAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDate(StockFinancialDisclosureScheduleAPIName, "actual_date", p.ActualDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockFinancialDisclosureScheduleFields, field) {
			return fmt.Errorf("disclosure_date: unknown field %q", field)
		}
	}

	return nil
}

// StockFinancialDisclosureScheduleItem is one row of the disclosure_date response.
type StockFinancialDisclosureScheduleItem struct {
	TSCode     string `json:"ts_code"`
	AnnDate    string `json:"ann_date"`
	EndDate    string `json:"end_date"`
	PreDate    string `json:"pre_date"`
	ActualDate string `json:"actual_date"`
	ModifyDate string `json:"modify_date"`
}

// StockFinancialDisclosureScheduleList is a list of disclosure_date rows.
type StockFinancialDisclosureScheduleList []*StockFinancialDisclosureScheduleItem

// FinancialDisclosureSchedule returns the disclosure schedule of the financial
// reports. The parameters select the stocks, the report periods and the
// disclosure dates to fetch, every parameter is optional.
//
// API: disclosure_date, see https://tushare.pro/document/2?doc_id=162.
// The API requires 2000 points and returns at most 6000 rows per request with no
// limit on the total. It documents no limit and offset, so the request is not
// paginated, and no frequency limit, so it falls back to the base rate limit of
// the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) FinancialDisclosureSchedule(ctx context.Context, params *StockFinancialDisclosureScheduleParams, opts ...*RequestOption) (StockFinancialDisclosureScheduleList, error) {
	if params == nil {
		params = &StockFinancialDisclosureScheduleParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockFinancialDisclosureScheduleAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockFinancialDisclosureScheduleList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
