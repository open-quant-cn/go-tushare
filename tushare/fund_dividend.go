package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fund_div response.
const (
	FundDividendFieldTSCode      = "ts_code"
	FundDividendFieldAnnDate     = "ann_date"
	FundDividendFieldImpAnndate  = "imp_anndate"
	FundDividendFieldBaseDate    = "base_date"
	FundDividendFieldDivProc     = "div_proc"
	FundDividendFieldRecordDate  = "record_date"
	FundDividendFieldExDate      = "ex_date"
	FundDividendFieldPayDate     = "pay_date"
	FundDividendFieldEarpayDate  = "earpay_date"
	FundDividendFieldNetExDate   = "net_ex_date"
	FundDividendFieldDivCash     = "div_cash"
	FundDividendFieldBaseUnit    = "base_unit"
	FundDividendFieldEarDistr    = "ear_distr"
	FundDividendFieldEarAmount   = "ear_amount"
	FundDividendFieldAccountDate = "account_date"
	FundDividendFieldBaseYear    = "base_year"
)

// Values accepted by the fund_div API.
var FundDividendFields = []string{
	FundDividendFieldTSCode,
	FundDividendFieldAnnDate,
	FundDividendFieldImpAnndate,
	FundDividendFieldBaseDate,
	FundDividendFieldDivProc,
	FundDividendFieldRecordDate,
	FundDividendFieldExDate,
	FundDividendFieldPayDate,
	FundDividendFieldEarpayDate,
	FundDividendFieldNetExDate,
	FundDividendFieldDivCash,
	FundDividendFieldBaseUnit,
	FundDividendFieldEarDistr,
	FundDividendFieldEarAmount,
	FundDividendFieldAccountDate,
	FundDividendFieldBaseYear,
}

// FundDividendAPIName is the name of the fund_div API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FundDividendAPIName = "fund_div"

// FundDividendParams holds the input parameters of the fund_div API.
// One of AnnDate, ExDate, PayDate and TSCode is required.
type FundDividendParams struct {
	// AnnDate is the day of the announcement, formatted as YYYYMMDD.
	AnnDate string `json:"ann_date,omitempty"`
	// ExDate is the ex dividend day, formatted as YYYYMMDD.
	ExDate string `json:"ex_date,omitempty"`
	// PayDate is the day the dividend is paid, formatted as YYYYMMDD.
	PayDate string `json:"pay_date,omitempty"`
	// TSCode is the TS fund code, the API does not document its format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FundDividendParams) validate() error {
	if p.AnnDate == "" && p.ExDate == "" && p.PayDate == "" && p.TSCode == "" {
		return fmt.Errorf("fund_div: ann_date, ex_date, pay_date or ts_code is required")
	}
	if err := validateDate(FundDividendAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDate(FundDividendAPIName, "ex_date", p.ExDate); err != nil {
		return err
	}
	if err := validateDate(FundDividendAPIName, "pay_date", p.PayDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(FundDividendFields, field) {
			return fmt.Errorf("fund_div: unknown field %q", field)
		}
	}

	return nil
}

// FundDividendItem is one row of the fund_div response.
type FundDividendItem struct {
	TSCode      string  `json:"ts_code"`
	AnnDate     string  `json:"ann_date"`
	ImpAnndate  string  `json:"imp_anndate"`
	BaseDate    string  `json:"base_date"`
	DivProc     string  `json:"div_proc"`
	RecordDate  string  `json:"record_date"`
	ExDate      string  `json:"ex_date"`
	PayDate     string  `json:"pay_date"`
	EarpayDate  string  `json:"earpay_date"`
	NetExDate   string  `json:"net_ex_date"`
	DivCash     float64 `json:"div_cash"`
	BaseUnit    float64 `json:"base_unit"`
	EarDistr    float64 `json:"ear_distr"`
	EarAmount   float64 `json:"ear_amount"`
	AccountDate string  `json:"account_date"`
	BaseYear    string  `json:"base_year"`
}

// FundDividendList is a list of fund_div rows.
type FundDividendList []*FundDividendItem

// Dividend returns the dividends of the public funds.
//
// API: fund_div, see https://tushare.pro/document/2?doc_id=120.
// The API requires 400 points and requires one of ann_date, ex_date, pay_date
// and ts_code. It documents no limit and offset, so the request is not
// paginated, and no frequency limit, so it falls back to the base rate limit
// of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) Dividend(ctx context.Context, params *FundDividendParams, opts ...*RequestOption) (FundDividendList, error) {
	if params == nil {
		params = &FundDividendParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FundDividendAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundDividendList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
