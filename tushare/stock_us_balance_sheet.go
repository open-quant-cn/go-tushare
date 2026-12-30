package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the us_balancesheet response.
const (
	USBalanceSheetFieldTSCode     = "ts_code"
	USBalanceSheetFieldEndDate    = "end_date"
	USBalanceSheetFieldIndType    = "ind_type"
	USBalanceSheetFieldName       = "name"
	USBalanceSheetFieldIndName    = "ind_name"
	USBalanceSheetFieldIndValue   = "ind_value"
	USBalanceSheetFieldReportType = "report_type"
)

// Values accepted by the us_balancesheet API.
var (
	usBalanceSheetReportTypes = []USBalanceSheetReportType{USBalanceSheetReportTypeQ1, USBalanceSheetReportTypeQ2, USBalanceSheetReportTypeQ3, USBalanceSheetReportTypeQ4}
	usBalanceSheetFields      = []string{
		USBalanceSheetFieldTSCode,
		USBalanceSheetFieldEndDate,
		USBalanceSheetFieldIndType,
		USBalanceSheetFieldName,
		USBalanceSheetFieldIndName,
		USBalanceSheetFieldIndValue,
		USBalanceSheetFieldReportType,
	}
)

// usBalanceSheetAPIName is the name of the us_balancesheet API, it also keys the
// rate limit declared by the API in apiRateLimits.
const usBalanceSheetAPIName = "us_balancesheet"

// USBalanceSheetReportType is the type of the report period.
type USBalanceSheetReportType string

// Values accepted by USBalanceSheetReportType.
const (
	// USBalanceSheetReportTypeQ1 is the first quarter report.
	USBalanceSheetReportTypeQ1 USBalanceSheetReportType = "Q1"
	// USBalanceSheetReportTypeQ2 is the half year report.
	USBalanceSheetReportTypeQ2 USBalanceSheetReportType = "Q2"
	// USBalanceSheetReportTypeQ3 is the third quarter report.
	USBalanceSheetReportTypeQ3 USBalanceSheetReportType = "Q3"
	// USBalanceSheetReportTypeQ4 is the annual report.
	USBalanceSheetReportTypeQ4 USBalanceSheetReportType = "Q4"
)

// USBalanceSheetParams holds the input parameters of the us_balancesheet API.
// TSCode is required.
type USBalanceSheetParams struct {
	// TSCode is the ticker of the US stock.
	TSCode string `json:"ts_code,omitempty"`
	// Period is the report period, formatted as YYYYMMDD.
	Period string `json:"period,omitempty"`
	// IndName filters the returned items by name.
	IndName string `json:"ind_name,omitempty"`
	// ReportType selects the type of the report period.
	ReportType USBalanceSheetReportType `json:"report_type,omitempty"`
	// StartDate is the first report period of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last report period of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *USBalanceSheetParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("us_balancesheet: ts_code is required")
	}
	if err := validateDate(usBalanceSheetAPIName, "period", p.Period); err != nil {
		return err
	}
	if p.ReportType != "" && !slices.Contains(usBalanceSheetReportTypes, p.ReportType) {
		return fmt.Errorf("us_balancesheet: invalid report_type %q", p.ReportType)
	}
	if err := validateDate(usBalanceSheetAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(usBalanceSheetAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(usBalanceSheetFields, field) {
			return fmt.Errorf("us_balancesheet: unknown field %q", field)
		}
	}

	return nil
}

// USBalanceSheetItem is one row of the us_balancesheet response.
type USBalanceSheetItem struct {
	TSCode     string  `json:"ts_code"`
	EndDate    string  `json:"end_date"`
	IndType    string  `json:"ind_type"`
	Name       string  `json:"name"`
	IndName    string  `json:"ind_name"`
	IndValue   float64 `json:"ind_value"`
	ReportType string  `json:"report_type"`
}

// USBalanceSheetList is a list of us_balancesheet rows.
type USBalanceSheetList []*USBalanceSheetItem

// USBalanceSheet returns the balance sheet items of a US stock.
//
// API: us_balancesheet, see https://tushare.pro/document/2?doc_id=395.
// The API requires a separately granted permission and documents no row
// limit. It documents no limit and offset, so the request is not paginated.
// It documents no frequency limit, so it falls back to the base rate limit of
// the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) USBalanceSheet(ctx context.Context, params *USBalanceSheetParams, opts ...*RequestOption) (USBalanceSheetList, error) {
	if params == nil {
		params = &USBalanceSheetParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: usBalanceSheetAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(USBalanceSheetList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
