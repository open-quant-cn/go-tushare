package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the us_cashflow response.
const (
	USCashFlowStatementFieldTSCode     = "ts_code"
	USCashFlowStatementFieldEndDate    = "end_date"
	USCashFlowStatementFieldIndType    = "ind_type"
	USCashFlowStatementFieldName       = "name"
	USCashFlowStatementFieldIndName    = "ind_name"
	USCashFlowStatementFieldIndValue   = "ind_value"
	USCashFlowStatementFieldReportType = "report_type"
)

// Values accepted by the us_cashflow API.
var (
	UsCashFlowStatementReportTypes = []USCashFlowStatementReportType{USCashFlowStatementReportTypeQ1, USCashFlowStatementReportTypeQ2, USCashFlowStatementReportTypeQ3, USCashFlowStatementReportTypeQ4}
	UsCashFlowStatementFields      = []string{
		USCashFlowStatementFieldTSCode,
		USCashFlowStatementFieldEndDate,
		USCashFlowStatementFieldIndType,
		USCashFlowStatementFieldName,
		USCashFlowStatementFieldIndName,
		USCashFlowStatementFieldIndValue,
		USCashFlowStatementFieldReportType,
	}
)

// UsCashFlowStatementAPIName is the name of the us_cashflow API, it also keys the
// rate limit declared by the API in apiRateLimits.
const UsCashFlowStatementAPIName = "us_cashflow"

// USCashFlowStatementReportType is the type of the report period.
type USCashFlowStatementReportType string

// Values accepted by USCashFlowStatementReportType.
const (
	// USCashFlowStatementReportTypeQ1 is the first quarter report.
	USCashFlowStatementReportTypeQ1 USCashFlowStatementReportType = "Q1"
	// USCashFlowStatementReportTypeQ2 is the half year report.
	USCashFlowStatementReportTypeQ2 USCashFlowStatementReportType = "Q2"
	// USCashFlowStatementReportTypeQ3 is the third quarter report.
	USCashFlowStatementReportTypeQ3 USCashFlowStatementReportType = "Q3"
	// USCashFlowStatementReportTypeQ4 is the annual report.
	USCashFlowStatementReportTypeQ4 USCashFlowStatementReportType = "Q4"
)

// USCashFlowStatementParams holds the input parameters of the us_cashflow
// API. TSCode is required.
type USCashFlowStatementParams struct {
	// TSCode is the ticker of the US stock.
	TSCode string `json:"ts_code,omitempty"`
	// Period is the report period, formatted as YYYYMMDD.
	Period string `json:"period,omitempty"`
	// IndName filters the returned items by name.
	IndName string `json:"ind_name,omitempty"`
	// ReportType selects the type of the report period.
	ReportType USCashFlowStatementReportType `json:"report_type,omitempty"`
	// StartDate is the first report period of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last report period of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *USCashFlowStatementParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("us_cashflow: ts_code is required")
	}
	if err := validateDate(UsCashFlowStatementAPIName, "period", p.Period); err != nil {
		return err
	}
	if p.ReportType != "" && !slices.Contains(UsCashFlowStatementReportTypes, p.ReportType) {
		return fmt.Errorf("us_cashflow: invalid report_type %q", p.ReportType)
	}
	if err := validateDate(UsCashFlowStatementAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(UsCashFlowStatementAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(UsCashFlowStatementFields, field) {
			return fmt.Errorf("us_cashflow: unknown field %q", field)
		}
	}

	return nil
}

// USCashFlowStatementItem is one row of the us_cashflow response.
type USCashFlowStatementItem struct {
	TSCode     string  `json:"ts_code"`
	EndDate    string  `json:"end_date"`
	IndType    string  `json:"ind_type"`
	Name       string  `json:"name"`
	IndName    string  `json:"ind_name"`
	IndValue   float64 `json:"ind_value"`
	ReportType string  `json:"report_type"`
}

// USCashFlowStatementList is a list of us_cashflow rows.
type USCashFlowStatementList []*USCashFlowStatementItem

// USCashFlowStatement returns the cash flow statement items of a US stock.
//
// API: us_cashflow, see https://tushare.pro/document/2?doc_id=396.
// The API requires a separately granted permission and documents no row
// limit. It documents no limit and offset, so the request is not paginated.
// It documents no frequency limit, so it falls back to the base rate limit of
// the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) USCashFlowStatement(ctx context.Context, params *USCashFlowStatementParams, opts ...*RequestOption) (USCashFlowStatementList, error) {
	if params == nil {
		params = &USCashFlowStatementParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: UsCashFlowStatementAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(USCashFlowStatementList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
