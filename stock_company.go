package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the stock_company response.
const (
	StockCompanyFieldTSCode        = "ts_code"
	StockCompanyFieldComName       = "com_name"
	StockCompanyFieldComID         = "com_id"
	StockCompanyFieldExchange      = "exchange"
	StockCompanyFieldChairman      = "chairman"
	StockCompanyFieldManager       = "manager"
	StockCompanyFieldSecretary     = "secretary"
	StockCompanyFieldRegCapital    = "reg_capital"
	StockCompanyFieldSetupDate     = "setup_date"
	StockCompanyFieldProvince      = "province"
	StockCompanyFieldCity          = "city"
	StockCompanyFieldIntroduction  = "introduction"
	StockCompanyFieldWebsite       = "website"
	StockCompanyFieldEmail         = "email"
	StockCompanyFieldOffice        = "office"
	StockCompanyFieldEmployees     = "employees"
	StockCompanyFieldMainBusiness  = "main_business"
	StockCompanyFieldBusinessScope = "business_scope"
)

// Values accepted by the stock_company API.
var (
	stockCompanyExchanges = []Exchange{ExchangeSSE, ExchangeSZSE, ExchangeBSE}
	stockCompanyFields    = []string{
		StockCompanyFieldTSCode,
		StockCompanyFieldComName,
		StockCompanyFieldComID,
		StockCompanyFieldExchange,
		StockCompanyFieldChairman,
		StockCompanyFieldManager,
		StockCompanyFieldSecretary,
		StockCompanyFieldRegCapital,
		StockCompanyFieldSetupDate,
		StockCompanyFieldProvince,
		StockCompanyFieldCity,
		StockCompanyFieldIntroduction,
		StockCompanyFieldWebsite,
		StockCompanyFieldEmail,
		StockCompanyFieldOffice,
		StockCompanyFieldEmployees,
		StockCompanyFieldMainBusiness,
		StockCompanyFieldBusinessScope,
	}
)

// stockCompanyAPIName is the name of the stock_company API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockCompanyAPIName = "stock_company"

// stockCompanyPageSize is the number of rows of a page, the API returns at
// most 4500 rows per call.
const stockCompanyPageSize = 4500

// StockCompanyParams holds the input parameters of the stock_company API.
type StockCompanyParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// Exchange is the exchange code.
	Exchange Exchange `json:"exchange,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockCompanyParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("stock_company: invalid ts_code %q", p.TSCode)
	}
	if p.Exchange != "" && !slices.Contains(stockCompanyExchanges, p.Exchange) {
		return fmt.Errorf("stock_company: invalid exchange %q", p.Exchange)
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockCompanyFields, field) {
			return fmt.Errorf("stock_company: unknown field %q", field)
		}
	}

	return nil
}

// StockCompanyItem is one row of the stock_company response.
type StockCompanyItem struct {
	TSCode        string   `json:"ts_code"`
	ComName       string   `json:"com_name"`
	ComID         string   `json:"com_id"`
	Exchange      Exchange `json:"exchange"`
	Chairman      string   `json:"chairman"`
	Manager       string   `json:"manager"`
	Secretary     string   `json:"secretary"`
	RegCapital    float64  `json:"reg_capital"`
	SetupDate     string   `json:"setup_date"`
	Province      string   `json:"province"`
	City          string   `json:"city"`
	Introduction  string   `json:"introduction"`
	Website       string   `json:"website"`
	Email         string   `json:"email"`
	Office        string   `json:"office"`
	Employees     int      `json:"employees"`
	MainBusiness  string   `json:"main_business"`
	BusinessScope string   `json:"business_scope"`
}

// StockCompanyList is a list of stock_company rows.
type StockCompanyList []*StockCompanyItem

// stockCompanyRequestParams are the params of a stock_company page.
type stockCompanyRequestParams struct {
	*StockCompanyParams
	page
}

// StockCompany returns the basic information of the listed companies,
// including the full name, the legal representative, the registered capital
// and the main business.
//
// API: stock_company, see https://tushare.pro/document/2?doc_id=112.
// The API requires 120 points and returns at most 4500 rows per call, the
// documentation suggests fetching the market exchange by exchange. The
// request is paginated with 4500 rows per page, and it documents no frequency
// limit, so every page falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) StockCompany(ctx context.Context, params *StockCompanyParams, opts ...*RequestOption) (StockCompanyList, error) {
	if params == nil {
		params = &StockCompanyParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName:  stockCompanyAPIName,
		Params:   &stockCompanyRequestParams{StockCompanyParams: params},
		Fields:   strings.Join(params.Fields, ","),
		Paginate: true,
		PageSize: stockCompanyPageSize,
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockCompanyList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
