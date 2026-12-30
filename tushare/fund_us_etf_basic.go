package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the us_etf_basic response.
const (
	FundUSETFBasicFieldTSCode          = "ts_code"
	FundUSETFBasicFieldName            = "name"
	FundUSETFBasicFieldEnname          = "enname"
	FundUSETFBasicFieldExchange        = "exchange"
	FundUSETFBasicFieldListDate        = "list_date"
	FundUSETFBasicFieldDelistDate      = "delist_date"
	FundUSETFBasicFieldListStatus      = "list_status"
	FundUSETFBasicFieldType            = "type"
	FundUSETFBasicFieldSetupCountry    = "setup_country"
	FundUSETFBasicFieldMgrName         = "mgr_name"
	FundUSETFBasicFieldCustodName      = "custod_name"
	FundUSETFBasicFieldInvestGoal      = "invest_goal"
	FundUSETFBasicFieldFundClassOper   = "fund_class_oper"
	FundUSETFBasicFieldFundType        = "fund_type"
	FundUSETFBasicFieldInvestField     = "invest_field"
	FundUSETFBasicFieldInvestStrat     = "invest_strat"
	FundUSETFBasicFieldDiviType        = "divi_type"
	FundUSETFBasicFieldDiviFreq        = "divi_freq"
	FundUSETFBasicFieldIndexCode       = "index_code"
	FundUSETFBasicFieldIndexName       = "index_name"
	FundUSETFBasicFieldCurrType        = "curr_type"
	FundUSETFBasicFieldIsLever         = "is_lever"
	FundUSETFBasicFieldLeverMult       = "lever_mult"
	FundUSETFBasicFieldLeverAdjustFreq = "lever_adjust_freq"
	FundUSETFBasicFieldMinPurRedemUnit = "min_pur_redem_unit"
	FundUSETFBasicFieldMinPurRedemCost = "min_pur_redem_cost"
	FundUSETFBasicFieldFundDesc        = "fund_desc"
)

// Values accepted by the us_etf_basic API.
var FundUSETFBasicFields = []string{
	FundUSETFBasicFieldTSCode,
	FundUSETFBasicFieldName,
	FundUSETFBasicFieldEnname,
	FundUSETFBasicFieldExchange,
	FundUSETFBasicFieldListDate,
	FundUSETFBasicFieldDelistDate,
	FundUSETFBasicFieldListStatus,
	FundUSETFBasicFieldType,
	FundUSETFBasicFieldSetupCountry,
	FundUSETFBasicFieldMgrName,
	FundUSETFBasicFieldCustodName,
	FundUSETFBasicFieldInvestGoal,
	FundUSETFBasicFieldFundClassOper,
	FundUSETFBasicFieldFundType,
	FundUSETFBasicFieldInvestField,
	FundUSETFBasicFieldInvestStrat,
	FundUSETFBasicFieldDiviType,
	FundUSETFBasicFieldDiviFreq,
	FundUSETFBasicFieldIndexCode,
	FundUSETFBasicFieldIndexName,
	FundUSETFBasicFieldCurrType,
	FundUSETFBasicFieldIsLever,
	FundUSETFBasicFieldLeverMult,
	FundUSETFBasicFieldLeverAdjustFreq,
	FundUSETFBasicFieldMinPurRedemUnit,
	FundUSETFBasicFieldMinPurRedemCost,
	FundUSETFBasicFieldFundDesc,
}

// FundUSETFBasicAPIName is the name of the us_etf_basic API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FundUSETFBasicAPIName = "us_etf_basic"

// FundUSETFBasicListStatus is the listing status of a US ETF.
type FundUSETFBasicListStatus string

// Values accepted by FundUSETFBasicListStatus.
const (
	FundUSETFBasicListStatusListed   FundUSETFBasicListStatus = "L"
	FundUSETFBasicListStatusDelisted FundUSETFBasicListStatus = "D"
	FundUSETFBasicListStatusPending  FundUSETFBasicListStatus = "P"
)

// FundUSETFBasicListStatuses are the listing statuses accepted by the us_etf_basic API.
var FundUSETFBasicListStatuses = []FundUSETFBasicListStatus{
	FundUSETFBasicListStatusListed,
	FundUSETFBasicListStatusDelisted,
	FundUSETFBasicListStatusPending,
}

// FundUSETFBasicExchange is the exchange a US ETF is listed on.
type FundUSETFBasicExchange string

// Values accepted by FundUSETFBasicExchange.
const (
	FundUSETFBasicExchangeNASDAQ   FundUSETFBasicExchange = "NASDAQ"
	FundUSETFBasicExchangeNYSE     FundUSETFBasicExchange = "NYSE"
	FundUSETFBasicExchangeNYSEARCA FundUSETFBasicExchange = "NYSEARCA"
	FundUSETFBasicExchangeBZX      FundUSETFBasicExchange = "BZX"
	FundUSETFBasicExchangeOTC      FundUSETFBasicExchange = "OTC"
)

// FundUSETFBasicExchanges are the exchanges accepted by the us_etf_basic API.
var FundUSETFBasicExchanges = []FundUSETFBasicExchange{
	FundUSETFBasicExchangeNASDAQ,
	FundUSETFBasicExchangeNYSE,
	FundUSETFBasicExchangeNYSEARCA,
	FundUSETFBasicExchangeBZX,
	FundUSETFBasicExchangeOTC,
}

// FundUSETFBasicParams holds the input parameters of the us_etf_basic API.
// Every parameter is optional.
type FundUSETFBasicParams struct {
	// TSCode is the code of a US ETF, the API does not document its format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// ListDate is the listing day, formatted as YYYYMMDD.
	ListDate string `json:"list_date,omitempty"`
	// ListStatus selects the listing status of the ETFs.
	ListStatus FundUSETFBasicListStatus `json:"list_status,omitempty"`
	// Exchange selects the exchange the ETFs are listed on.
	Exchange FundUSETFBasicExchange `json:"exchange,omitempty"`
	// MgrName is the name of the manager of the ETFs.
	MgrName string `json:"mgr_name,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FundUSETFBasicParams) validate() error {
	if err := validateDate(FundUSETFBasicAPIName, "list_date", p.ListDate); err != nil {
		return err
	}
	if p.ListStatus != "" && !slices.Contains(FundUSETFBasicListStatuses, p.ListStatus) {
		return fmt.Errorf("us_etf_basic: invalid list_status %q", p.ListStatus)
	}
	if p.Exchange != "" && !slices.Contains(FundUSETFBasicExchanges, p.Exchange) {
		return fmt.Errorf("us_etf_basic: invalid exchange %q", p.Exchange)
	}
	for _, field := range p.Fields {
		if !slices.Contains(FundUSETFBasicFields, field) {
			return fmt.Errorf("us_etf_basic: unknown field %q", field)
		}
	}

	return nil
}

// FundUSETFBasicItem is one row of the us_etf_basic response.
type FundUSETFBasicItem struct {
	TSCode          string `json:"ts_code"`
	Name            string `json:"name"`
	Enname          string `json:"enname"`
	Exchange        string `json:"exchange"`
	ListDate        string `json:"list_date"`
	DelistDate      string `json:"delist_date"`
	ListStatus      string `json:"list_status"`
	Type            string `json:"type"`
	SetupCountry    string `json:"setup_country"`
	MgrName         string `json:"mgr_name"`
	CustodName      string `json:"custod_name"`
	InvestGoal      string `json:"invest_goal"`
	FundClassOper   string `json:"fund_class_oper"`
	FundType        string `json:"fund_type"`
	InvestField     string `json:"invest_field"`
	InvestStrat     string `json:"invest_strat"`
	DiviType        string `json:"divi_type"`
	DiviFreq        string `json:"divi_freq"`
	IndexCode       string `json:"index_code"`
	IndexName       string `json:"index_name"`
	CurrType        string `json:"curr_type"`
	IsLever         string `json:"is_lever"`
	LeverMult       string `json:"lever_mult"`
	LeverAdjustFreq string `json:"lever_adjust_freq"`
	MinPurRedemUnit string `json:"min_pur_redem_unit"`
	MinPurRedemCost string `json:"min_pur_redem_cost"`
	FundDesc        string `json:"fund_desc"`
}

// FundUSETFBasicList is a list of us_etf_basic rows.
type FundUSETFBasicList []*FundUSETFBasicItem

// USETFBasic returns the basic information of the ETFs listed on the US
// exchanges, the data covers the NYSE, the NASDAQ and a part of the OTC
// market.
//
// API: us_etf_basic, see https://tushare.pro/document/2?doc_id=504.
// The API requires 5000 points and returns at most 6000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) USETFBasic(ctx context.Context, params *FundUSETFBasicParams, opts ...*RequestOption) (FundUSETFBasicList, error) {
	if params == nil {
		params = &FundUSETFBasicParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FundUSETFBasicAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundUSETFBasicList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
