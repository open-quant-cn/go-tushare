package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the etf_basic response.
const (
	FundETFBasicFieldTSCode     = "ts_code"
	FundETFBasicFieldCsname     = "csname"
	FundETFBasicFieldExtname    = "extname"
	FundETFBasicFieldCname      = "cname"
	FundETFBasicFieldIndexCode  = "index_code"
	FundETFBasicFieldIndexName  = "index_name"
	FundETFBasicFieldSetupDate  = "setup_date"
	FundETFBasicFieldListDate   = "list_date"
	FundETFBasicFieldListStatus = "list_status"
	FundETFBasicFieldExchange   = "exchange"
	FundETFBasicFieldMgrName    = "mgr_name"
	FundETFBasicFieldCustodName = "custod_name"
	FundETFBasicFieldMgtFee     = "mgt_fee"
	FundETFBasicFieldEtfType    = "etf_type"
	FundETFBasicFieldEtflof     = "etflof"
)

// Values accepted by the etf_basic API.
var FundETFBasicFields = []string{
	FundETFBasicFieldTSCode,
	FundETFBasicFieldCsname,
	FundETFBasicFieldExtname,
	FundETFBasicFieldCname,
	FundETFBasicFieldIndexCode,
	FundETFBasicFieldIndexName,
	FundETFBasicFieldSetupDate,
	FundETFBasicFieldListDate,
	FundETFBasicFieldListStatus,
	FundETFBasicFieldExchange,
	FundETFBasicFieldMgrName,
	FundETFBasicFieldCustodName,
	FundETFBasicFieldMgtFee,
	FundETFBasicFieldEtfType,
	FundETFBasicFieldEtflof,
}

// FundETFBasicAPIName is the name of the etf_basic API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FundETFBasicAPIName = "etf_basic"

// FundETFBasicListStatus is the listing status of an ETF.
type FundETFBasicListStatus string

// Values accepted by FundETFBasicListStatus.
const (
	FundETFBasicListStatusListed   FundETFBasicListStatus = "L"
	FundETFBasicListStatusDelisted FundETFBasicListStatus = "D"
	FundETFBasicListStatusPending  FundETFBasicListStatus = "P"
)

// FundETFBasicListStatuses are the listing statuses accepted by the etf_basic API.
var FundETFBasicListStatuses = []FundETFBasicListStatus{
	FundETFBasicListStatusListed,
	FundETFBasicListStatusDelisted,
	FundETFBasicListStatusPending,
}

// FundETFBasicExchange is the exchange an ETF is listed on, the API uses its own codes.
type FundETFBasicExchange string

// Values accepted by FundETFBasicExchange.
const (
	FundETFBasicExchangeSH FundETFBasicExchange = "SH"
	FundETFBasicExchangeSZ FundETFBasicExchange = "SZ"
)

// FundETFBasicExchanges are the exchanges accepted by the etf_basic API.
var FundETFBasicExchanges = []FundETFBasicExchange{
	FundETFBasicExchangeSH,
	FundETFBasicExchangeSZ,
}

// FundETFBasicParams holds the input parameters of the etf_basic API.
// Every parameter is optional.
type FundETFBasicParams struct {
	// TSCode is the TS fund code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// IndexCode is the code of the index the ETF tracks, the API does not document its format, so it is sent as is.
	IndexCode string `json:"index_code,omitempty"`
	// ListDate is the listing day, formatted as YYYYMMDD.
	ListDate string `json:"list_date,omitempty"`
	// ListStatus selects the listing status of the ETFs.
	ListStatus FundETFBasicListStatus `json:"list_status,omitempty"`
	// Exchange selects the exchange the ETFs are listed on.
	Exchange FundETFBasicExchange `json:"exchange,omitempty"`
	// Mgr is the short name of the manager of the ETFs, for example Huaxia Fund.
	Mgr string `json:"mgr,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FundETFBasicParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("etf_basic: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(FundETFBasicAPIName, "list_date", p.ListDate); err != nil {
		return err
	}
	if p.ListStatus != "" && !slices.Contains(FundETFBasicListStatuses, p.ListStatus) {
		return fmt.Errorf("etf_basic: invalid list_status %q", p.ListStatus)
	}
	if p.Exchange != "" && !slices.Contains(FundETFBasicExchanges, p.Exchange) {
		return fmt.Errorf("etf_basic: invalid exchange %q", p.Exchange)
	}
	for _, field := range p.Fields {
		if !slices.Contains(FundETFBasicFields, field) {
			return fmt.Errorf("etf_basic: unknown field %q", field)
		}
	}

	return nil
}

// FundETFBasicItem is one row of the etf_basic response.
type FundETFBasicItem struct {
	TSCode     string  `json:"ts_code"`
	Csname     string  `json:"csname"`
	Extname    string  `json:"extname"`
	Cname      string  `json:"cname"`
	IndexCode  string  `json:"index_code"`
	IndexName  string  `json:"index_name"`
	SetupDate  string  `json:"setup_date"`
	ListDate   string  `json:"list_date"`
	ListStatus string  `json:"list_status"`
	Exchange   string  `json:"exchange"`
	MgrName    string  `json:"mgr_name"`
	CustodName string  `json:"custod_name"`
	MgtFee     float64 `json:"mgt_fee"`
	EtfType    string  `json:"etf_type"`
	Etflof     string  `json:"etflof"`
}

// FundETFBasicList is a list of etf_basic rows.
type FundETFBasicList []*FundETFBasicItem

// ETFBasic returns the basic information of the ETFs listed in China, the
// QDII funds included.
//
// API: etf_basic, see https://tushare.pro/document/2?doc_id=385.
// The API requires 5000 points, 8000 points allow 500 requests per minute. It
// returns at most 5000 rows per request. It documents no limit and offset, so
// the request is not paginated. The 5000 points tier documents no requests per
// minute, so the request falls back to the base rate limit of the client,
// WithPoints selects the 8000 points tier.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) ETFBasic(ctx context.Context, params *FundETFBasicParams, opts ...*RequestOption) (FundETFBasicList, error) {
	if params == nil {
		params = &FundETFBasicParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FundETFBasicAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundETFBasicList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
