package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the us_income response.
const (
	USIncomeStatementFieldTSCode     = "ts_code"
	USIncomeStatementFieldEndDate    = "end_date"
	USIncomeStatementFieldIndType    = "ind_type"
	USIncomeStatementFieldName       = "name"
	USIncomeStatementFieldIndName    = "ind_name"
	USIncomeStatementFieldIndValue   = "ind_value"
	USIncomeStatementFieldReportType = "report_type"
)

// Values accepted by the us_income API.
var (
	usIncomeStatementReportTypes = []USIncomeStatementReportType{USIncomeStatementReportTypeQ1, USIncomeStatementReportTypeQ2, USIncomeStatementReportTypeQ3, USIncomeStatementReportTypeQ4}
	usIncomeStatementFields      = []string{
		USIncomeStatementFieldTSCode,
		USIncomeStatementFieldEndDate,
		USIncomeStatementFieldIndType,
		USIncomeStatementFieldName,
		USIncomeStatementFieldIndName,
		USIncomeStatementFieldIndValue,
		USIncomeStatementFieldReportType,
	}
)

// usIncomeStatementAPIName is the name of the us_income API, it also keys the
// rate limit declared by the API in apiRateLimits.
const usIncomeStatementAPIName = "us_income"

// USIncomeStatementReportType is the type of the report period.
type USIncomeStatementReportType string

// Values accepted by USIncomeStatementReportType.
const (
	// USIncomeStatementReportTypeQ1 is the first quarter report.
	USIncomeStatementReportTypeQ1 USIncomeStatementReportType = "Q1"
	// USIncomeStatementReportTypeQ2 is the half year report.
	USIncomeStatementReportTypeQ2 USIncomeStatementReportType = "Q2"
	// USIncomeStatementReportTypeQ3 is the third quarter report.
	USIncomeStatementReportTypeQ3 USIncomeStatementReportType = "Q3"
	// USIncomeStatementReportTypeQ4 is the annual report.
	USIncomeStatementReportTypeQ4 USIncomeStatementReportType = "Q4"
)

// USIncomeStatementParams holds the input parameters of the us_income API.
// TSCode is required.
type USIncomeStatementParams struct {
	// TSCode is the ticker of the US stock.
	TSCode string `json:"ts_code,omitempty"`
	// Period is the report period, formatted as YYYYMMDD.
	Period string `json:"period,omitempty"`
	// IndName filters the returned items by name.
	IndName string `json:"ind_name,omitempty"`
	// ReportType selects the type of the report period.
	ReportType USIncomeStatementReportType `json:"report_type,omitempty"`
	// StartDate is the first report period of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last report period of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *USIncomeStatementParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("us_income: ts_code is required")
	}
	if err := validateDate(usIncomeStatementAPIName, "period", p.Period); err != nil {
		return err
	}
	if p.ReportType != "" && !slices.Contains(usIncomeStatementReportTypes, p.ReportType) {
		return fmt.Errorf("us_income: invalid report_type %q", p.ReportType)
	}
	if err := validateDate(usIncomeStatementAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(usIncomeStatementAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(usIncomeStatementFields, field) {
			return fmt.Errorf("us_income: unknown field %q", field)
		}
	}

	return nil
}

// USIncomeStatementItem is one row of the us_income response.
type USIncomeStatementItem struct {
	TSCode     string  `json:"ts_code"`
	EndDate    string  `json:"end_date"`
	IndType    string  `json:"ind_type"`
	Name       string  `json:"name"`
	IndName    string  `json:"ind_name"`
	IndValue   float64 `json:"ind_value"`
	ReportType string  `json:"report_type"`
}

// USIncomeStatementList is a list of us_income rows.
type USIncomeStatementList []*USIncomeStatementItem

// USIncomeStatement returns the income statement items of a US stock.
//
// API: us_income, see https://tushare.pro/document/2?doc_id=394.
// The API requires a separately granted permission and documents no row
// limit. It documents no limit and offset, so the request is not paginated.
// It documents no frequency limit, so it falls back to the base rate limit of
// the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) USIncomeStatement(ctx context.Context, params *USIncomeStatementParams, opts ...*RequestOption) (USIncomeStatementList, error) {
	if params == nil {
		params = &USIncomeStatementParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: usIncomeStatementAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(USIncomeStatementList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
