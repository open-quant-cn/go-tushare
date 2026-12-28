package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the dividend response.
const (
	StockDividendFieldTSCode      = "ts_code"
	StockDividendFieldEndDate     = "end_date"
	StockDividendFieldAnnDate     = "ann_date"
	StockDividendFieldDivProc     = "div_proc"
	StockDividendFieldStkDiv      = "stk_div"
	StockDividendFieldStkBoRate   = "stk_bo_rate"
	StockDividendFieldStkCoRate   = "stk_co_rate"
	StockDividendFieldCashDiv     = "cash_div"
	StockDividendFieldCashDivTax  = "cash_div_tax"
	StockDividendFieldRecordDate  = "record_date"
	StockDividendFieldExDate      = "ex_date"
	StockDividendFieldPayDate     = "pay_date"
	StockDividendFieldDivListdate = "div_listdate"
	StockDividendFieldImpAnnDate  = "imp_ann_date"
	StockDividendFieldBaseDate    = "base_date"
	StockDividendFieldBaseShare   = "base_share"
)

// Values accepted by the dividend API.
var stockDividendFields = []string{
	StockDividendFieldTSCode,
	StockDividendFieldEndDate,
	StockDividendFieldAnnDate,
	StockDividendFieldDivProc,
	StockDividendFieldStkDiv,
	StockDividendFieldStkBoRate,
	StockDividendFieldStkCoRate,
	StockDividendFieldCashDiv,
	StockDividendFieldCashDivTax,
	StockDividendFieldRecordDate,
	StockDividendFieldExDate,
	StockDividendFieldPayDate,
	StockDividendFieldDivListdate,
	StockDividendFieldImpAnnDate,
	StockDividendFieldBaseDate,
	StockDividendFieldBaseShare,
}

// stockDividendAPIName is the name of the dividend API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockDividendAPIName = "dividend"

// stockDividendMinDate is the first date the API has data for, the API
// documents that its data starts on 2000-01-01.
const stockDividendMinDate = "20000101"

// validateDividendDate checks that a date parameter of the API is empty, a real
// date formatted as YYYYMMDD and not earlier than the first date the API has
// data for.
func validateDividendDate(name, value string) error {
	if err := validateDate(stockDividendAPIName, name, value); err != nil {
		return err
	}
	if value != "" && value < stockDividendMinDate {
		return fmt.Errorf("dividend: %s %q is earlier than %s", name, value, stockDividendMinDate)
	}

	return nil
}

// StockDividendParams holds the input parameters of the dividend API.
// At least one of TSCode, AnnDate, RecordDate, ExDate, ImpAnnDate and DivProc
// is required.
type StockDividendParams struct {
	// TSCode is the TS code of the stock, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// AnnDate is the announcement date, formatted as YYYYMMDD.
	AnnDate string `json:"ann_date,omitempty"`
	// RecordDate is the record date of the shares, formatted as YYYYMMDD.
	RecordDate string `json:"record_date,omitempty"`
	// ExDate is the ex dividend date, formatted as YYYYMMDD.
	ExDate string `json:"ex_date,omitempty"`
	// ImpAnnDate is the implementation announcement date, formatted as YYYYMMDD.
	ImpAnnDate string `json:"imp_ann_date,omitempty"`
	// DivProc is the implementation progress.
	DivProc string `json:"div_proc,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockDividendParams) validate() error {
	if p.TSCode == "" && p.AnnDate == "" && p.RecordDate == "" && p.ExDate == "" && p.ImpAnnDate == "" && p.DivProc == "" {
		return fmt.Errorf("dividend: at least one of ts_code, ann_date, record_date, ex_date, imp_ann_date and div_proc is required")
	}
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("dividend: invalid ts_code %q", p.TSCode)
	}
	if err := validateDividendDate("ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDividendDate("record_date", p.RecordDate); err != nil {
		return err
	}
	if err := validateDividendDate("ex_date", p.ExDate); err != nil {
		return err
	}
	if err := validateDividendDate("imp_ann_date", p.ImpAnnDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockDividendFields, field) {
			return fmt.Errorf("dividend: unknown field %q", field)
		}
	}

	return nil
}

// StockDividendItem is one row of the dividend response.
type StockDividendItem struct {
	TSCode      string  `json:"ts_code"`
	EndDate     string  `json:"end_date"`
	AnnDate     string  `json:"ann_date"`
	DivProc     string  `json:"div_proc"`
	StkDiv      float64 `json:"stk_div"`
	StkBoRate   float64 `json:"stk_bo_rate"`
	StkCoRate   float64 `json:"stk_co_rate"`
	CashDiv     float64 `json:"cash_div"`
	CashDivTax  float64 `json:"cash_div_tax"`
	RecordDate  string  `json:"record_date"`
	ExDate      string  `json:"ex_date"`
	PayDate     string  `json:"pay_date"`
	DivListdate string  `json:"div_listdate"`
	ImpAnnDate  string  `json:"imp_ann_date"`
	BaseDate    string  `json:"base_date"`
	BaseShare   float64 `json:"base_share"`
}

// StockDividendList is a list of dividend rows.
type StockDividendList []*StockDividendItem

// Dividend returns the dividend and bonus share data of a listed company. The
// parameters select the stock, the announcement dates and the implementation
// progress to fetch, at least one of them is required.
//
// API: dividend, see https://tushare.pro/document/2?doc_id=103.
// The API requires 2000 points, is updated between 20:00 and 21:00 every day
// and returns at most 2000 rows per request. It documents that its data starts
// on 2000-01-01, so the dates before 20000101 are rejected. It documents no
// limit and offset, so the request is not paginated, and no frequency limit, so
// it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) Dividend(ctx context.Context, params *StockDividendParams, opts ...*RequestOption) (StockDividendList, error) {
	if params == nil {
		params = &StockDividendParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockDividendAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDividendList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
