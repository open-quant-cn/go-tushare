package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fund_company response.
const (
	FundManagementCompanyFieldName         = "name"
	FundManagementCompanyFieldShortname    = "shortname"
	FundManagementCompanyFieldShortEnname  = "short_enname"
	FundManagementCompanyFieldProvince     = "province"
	FundManagementCompanyFieldCity         = "city"
	FundManagementCompanyFieldAddress      = "address"
	FundManagementCompanyFieldPhone        = "phone"
	FundManagementCompanyFieldOffice       = "office"
	FundManagementCompanyFieldWebsite      = "website"
	FundManagementCompanyFieldChairman     = "chairman"
	FundManagementCompanyFieldManager      = "manager"
	FundManagementCompanyFieldRegCapital   = "reg_capital"
	FundManagementCompanyFieldSetupDate    = "setup_date"
	FundManagementCompanyFieldEndDate      = "end_date"
	FundManagementCompanyFieldEmployees    = "employees"
	FundManagementCompanyFieldMainBusiness = "main_business"
	FundManagementCompanyFieldOrgCode      = "org_code"
	FundManagementCompanyFieldCreditCode   = "credit_code"
)

// Values accepted by the fund_company API.
var FundManagementCompanyFields = []string{
	FundManagementCompanyFieldName,
	FundManagementCompanyFieldShortname,
	FundManagementCompanyFieldShortEnname,
	FundManagementCompanyFieldProvince,
	FundManagementCompanyFieldCity,
	FundManagementCompanyFieldAddress,
	FundManagementCompanyFieldPhone,
	FundManagementCompanyFieldOffice,
	FundManagementCompanyFieldWebsite,
	FundManagementCompanyFieldChairman,
	FundManagementCompanyFieldManager,
	FundManagementCompanyFieldRegCapital,
	FundManagementCompanyFieldSetupDate,
	FundManagementCompanyFieldEndDate,
	FundManagementCompanyFieldEmployees,
	FundManagementCompanyFieldMainBusiness,
	FundManagementCompanyFieldOrgCode,
	FundManagementCompanyFieldCreditCode,
}

// FundManagementCompanyAPIName is the name of the fund_company API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FundManagementCompanyAPIName = "fund_company"

// FundManagementCompanyParams holds the input parameters of the fund_company API.
// The API accepts no input parameter.
type FundManagementCompanyParams struct {
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FundManagementCompanyParams) validate() error {
	for _, field := range p.Fields {
		if !slices.Contains(FundManagementCompanyFields, field) {
			return fmt.Errorf("fund_company: unknown field %q", field)
		}
	}

	return nil
}

// FundManagementCompanyItem is one row of the fund_company response.
type FundManagementCompanyItem struct {
	Name         string  `json:"name"`
	Shortname    string  `json:"shortname"`
	ShortEnname  string  `json:"short_enname"`
	Province     string  `json:"province"`
	City         string  `json:"city"`
	Address      string  `json:"address"`
	Phone        string  `json:"phone"`
	Office       string  `json:"office"`
	Website      string  `json:"website"`
	Chairman     string  `json:"chairman"`
	Manager      string  `json:"manager"`
	RegCapital   float64 `json:"reg_capital"`
	SetupDate    string  `json:"setup_date"`
	EndDate      string  `json:"end_date"`
	Employees    float64 `json:"employees"`
	MainBusiness string  `json:"main_business"`
	OrgCode      string  `json:"org_code"`
	CreditCode   string  `json:"credit_code"`
}

// FundManagementCompanyList is a list of fund_company rows.
type FundManagementCompanyList []*FundManagementCompanyItem

// ManagementCompany returns the list of the public fund management companies.
//
// API: fund_company, see https://tushare.pro/document/2?doc_id=118.
// The API requires 1500 points, accepts no input parameter and returns every
// company in a single request, so the request is not paginated. It documents
// no frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) ManagementCompany(ctx context.Context, params *FundManagementCompanyParams, opts ...*RequestOption) (FundManagementCompanyList, error) {
	if params == nil {
		params = &FundManagementCompanyParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FundManagementCompanyAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundManagementCompanyList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
