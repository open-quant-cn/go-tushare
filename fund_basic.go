package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fund_basic response.
const (
	FundBasicFieldTSCode        = "ts_code"
	FundBasicFieldName          = "name"
	FundBasicFieldManagement    = "management"
	FundBasicFieldCustodian     = "custodian"
	FundBasicFieldFundType      = "fund_type"
	FundBasicFieldFoundDate     = "found_date"
	FundBasicFieldDueDate       = "due_date"
	FundBasicFieldListDate      = "list_date"
	FundBasicFieldIssueDate     = "issue_date"
	FundBasicFieldDelistDate    = "delist_date"
	FundBasicFieldIssueAmount   = "issue_amount"
	FundBasicFieldMFee          = "m_fee"
	FundBasicFieldCFee          = "c_fee"
	FundBasicFieldDurationYear  = "duration_year"
	FundBasicFieldPValue        = "p_value"
	FundBasicFieldMinAmount     = "min_amount"
	FundBasicFieldExpReturn     = "exp_return"
	FundBasicFieldBenchmark     = "benchmark"
	FundBasicFieldStatus        = "status"
	FundBasicFieldInvestType    = "invest_type"
	FundBasicFieldType          = "type"
	FundBasicFieldTrustee       = "trustee"
	FundBasicFieldPurcStartdate = "purc_startdate"
	FundBasicFieldRedmStartdate = "redm_startdate"
	FundBasicFieldMarket        = "market"
)

// Values accepted by the fund_basic API.
var fundBasicFields = []string{
	FundBasicFieldTSCode,
	FundBasicFieldName,
	FundBasicFieldManagement,
	FundBasicFieldCustodian,
	FundBasicFieldFundType,
	FundBasicFieldFoundDate,
	FundBasicFieldDueDate,
	FundBasicFieldListDate,
	FundBasicFieldIssueDate,
	FundBasicFieldDelistDate,
	FundBasicFieldIssueAmount,
	FundBasicFieldMFee,
	FundBasicFieldCFee,
	FundBasicFieldDurationYear,
	FundBasicFieldPValue,
	FundBasicFieldMinAmount,
	FundBasicFieldExpReturn,
	FundBasicFieldBenchmark,
	FundBasicFieldStatus,
	FundBasicFieldInvestType,
	FundBasicFieldType,
	FundBasicFieldTrustee,
	FundBasicFieldPurcStartdate,
	FundBasicFieldRedmStartdate,
	FundBasicFieldMarket,
}

// fundBasicAPIName is the name of the fund_basic API, it also keys the
// rate limit declared by the API in apiRateLimits.
const fundBasicAPIName = "fund_basic"

// FundBasicMarket is the market a fund is traded on.
type FundBasicMarket string

// Values accepted by FundBasicMarket.
const (
	FundBasicMarketExchange FundBasicMarket = "E"
	FundBasicMarketOTC      FundBasicMarket = "O"
)

// fundBasicMarkets are the markets accepted by the fund_basic API.
var fundBasicMarkets = []FundBasicMarket{
	FundBasicMarketExchange,
	FundBasicMarketOTC,
}

// FundBasicStatus is the status of a fund.
type FundBasicStatus string

// Values accepted by FundBasicStatus.
const (
	FundBasicStatusDelisted FundBasicStatus = "D"
	FundBasicStatusIssuing  FundBasicStatus = "I"
	FundBasicStatusListed   FundBasicStatus = "L"
)

// fundBasicStatuses are the statuses accepted by the fund_basic API.
var fundBasicStatuses = []FundBasicStatus{
	FundBasicStatusDelisted,
	FundBasicStatusIssuing,
	FundBasicStatusListed,
}

// FundBasicParams holds the input parameters of the fund_basic API.
// Every parameter is optional.
type FundBasicParams struct {
	// TSCode is the TS fund code, the API does not document its format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// Market selects the market of the funds, it defaults to FundBasicMarketExchange.
	Market FundBasicMarket `json:"market,omitempty"`
	// Status selects the status of the funds.
	Status FundBasicStatus `json:"status,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FundBasicParams) validate() error {
	if p.Market != "" && !slices.Contains(fundBasicMarkets, p.Market) {
		return fmt.Errorf("fund_basic: invalid market %q", p.Market)
	}
	if p.Status != "" && !slices.Contains(fundBasicStatuses, p.Status) {
		return fmt.Errorf("fund_basic: invalid status %q", p.Status)
	}
	for _, field := range p.Fields {
		if !slices.Contains(fundBasicFields, field) {
			return fmt.Errorf("fund_basic: unknown field %q", field)
		}
	}

	return nil
}

// FundBasicItem is one row of the fund_basic response.
type FundBasicItem struct {
	TSCode        string  `json:"ts_code"`
	Name          string  `json:"name"`
	Management    string  `json:"management"`
	Custodian     string  `json:"custodian"`
	FundType      string  `json:"fund_type"`
	FoundDate     string  `json:"found_date"`
	DueDate       string  `json:"due_date"`
	ListDate      string  `json:"list_date"`
	IssueDate     string  `json:"issue_date"`
	DelistDate    string  `json:"delist_date"`
	IssueAmount   float64 `json:"issue_amount"`
	MFee          float64 `json:"m_fee"`
	CFee          float64 `json:"c_fee"`
	DurationYear  float64 `json:"duration_year"`
	PValue        float64 `json:"p_value"`
	MinAmount     float64 `json:"min_amount"`
	ExpReturn     float64 `json:"exp_return"`
	Benchmark     string  `json:"benchmark"`
	Status        string  `json:"status"`
	InvestType    string  `json:"invest_type"`
	Type          string  `json:"type"`
	Trustee       string  `json:"trustee"`
	PurcStartdate string  `json:"purc_startdate"`
	RedmStartdate string  `json:"redm_startdate"`
	Market        string  `json:"market"`
}

// FundBasicList is a list of fund_basic rows.
type FundBasicList []*FundBasicItem

// Basic returns the list of the public funds, both the exchange traded and
// the over the counter funds are supported.
//
// API: fund_basic, see https://tushare.pro/document/2?doc_id=19.
// The API requires 2000 points and returns at most 15000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) Basic(ctx context.Context, params *FundBasicParams, opts ...*RequestOption) (FundBasicList, error) {
	if params == nil {
		params = &FundBasicParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: fundBasicAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundBasicList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
