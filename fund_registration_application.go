package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the csrc_fund_new response.
const (
	FundRegistrationApplicationFieldTitle          = "title"
	FundRegistrationApplicationFieldCompany        = "company"
	FundRegistrationApplicationFieldFundName       = "fund_name"
	FundRegistrationApplicationFieldType           = "type"
	FundRegistrationApplicationFieldReportDate     = "report_date"
	FundRegistrationApplicationFieldStatus         = "status"
	FundRegistrationApplicationFieldStatusDate     = "status_date"
	FundRegistrationApplicationFieldReportCategory = "report_category"
	FundRegistrationApplicationFieldHasLicense     = "has_license"
)

// Values accepted by the csrc_fund_new API.
var fundRegistrationApplicationFields = []string{
	FundRegistrationApplicationFieldTitle,
	FundRegistrationApplicationFieldCompany,
	FundRegistrationApplicationFieldFundName,
	FundRegistrationApplicationFieldType,
	FundRegistrationApplicationFieldReportDate,
	FundRegistrationApplicationFieldStatus,
	FundRegistrationApplicationFieldStatusDate,
	FundRegistrationApplicationFieldReportCategory,
	FundRegistrationApplicationFieldHasLicense,
}

// fundRegistrationApplicationAPIName is the name of the csrc_fund_new API, it also keys the
// rate limit declared by the API in apiRateLimits.
const fundRegistrationApplicationAPIName = "csrc_fund_new"

// FundRegistrationApplicationParams holds the input parameters of the csrc_fund_new API.
// Every parameter is optional.
type FundRegistrationApplicationParams struct {
	// Company is the name of the fund company.
	Company string `json:"company,omitempty"`
	// ReportDate is the day the application was reported, formatted as YYYYMMDD.
	ReportDate string `json:"report_date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FundRegistrationApplicationParams) validate() error {
	if err := validateDate(fundRegistrationApplicationAPIName, "report_date", p.ReportDate); err != nil {
		return err
	}
	if err := validateDate(fundRegistrationApplicationAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(fundRegistrationApplicationAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(fundRegistrationApplicationFields, field) {
			return fmt.Errorf("csrc_fund_new: unknown field %q", field)
		}
	}

	return nil
}

// FundRegistrationApplicationItem is one row of the csrc_fund_new response.
type FundRegistrationApplicationItem struct {
	Title          string `json:"title"`
	Company        string `json:"company"`
	FundName       string `json:"fund_name"`
	Type           string `json:"type"`
	ReportDate     string `json:"report_date"`
	Status         string `json:"status"`
	StatusDate     string `json:"status_date"`
	ReportCategory string `json:"report_category"`
	HasLicense     string `json:"has_license"`
}

// FundRegistrationApplicationList is a list of csrc_fund_new rows.
type FundRegistrationApplicationList []*FundRegistrationApplicationItem

// RegistrationApplication returns the funds applied to the CSRC for
// registration, both the new applications and the changes of a registration
// are returned.
//
// API: csrc_fund_new, see https://tushare.pro/document/2?doc_id=537.
// The API requires 5000 points and returns at most 3000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) RegistrationApplication(ctx context.Context, params *FundRegistrationApplicationParams, opts ...*RequestOption) (FundRegistrationApplicationList, error) {
	if params == nil {
		params = &FundRegistrationApplicationParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: fundRegistrationApplicationAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundRegistrationApplicationList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
