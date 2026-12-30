package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fina_audit response.
const (
	StockFinancialAuditFieldTSCode      = "ts_code"
	StockFinancialAuditFieldAnnDate     = "ann_date"
	StockFinancialAuditFieldEndDate     = "end_date"
	StockFinancialAuditFieldAuditResult = "audit_result"
	StockFinancialAuditFieldAuditFees   = "audit_fees"
	StockFinancialAuditFieldAuditAgency = "audit_agency"
	StockFinancialAuditFieldAuditSign   = "audit_sign"
)

// Values accepted by the fina_audit API.
var StockFinancialAuditFields = []string{
	StockFinancialAuditFieldTSCode,
	StockFinancialAuditFieldAnnDate,
	StockFinancialAuditFieldEndDate,
	StockFinancialAuditFieldAuditResult,
	StockFinancialAuditFieldAuditFees,
	StockFinancialAuditFieldAuditAgency,
	StockFinancialAuditFieldAuditSign,
}

// StockFinancialAuditAPIName is the name of the fina_audit API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockFinancialAuditAPIName = "fina_audit"

// StockFinancialAuditParams holds the input parameters of the fina_audit API.
// TSCode is required.
type StockFinancialAuditParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// AnnDate is the announcement date, formatted as YYYYMMDD.
	AnnDate string `json:"ann_date,omitempty"`
	// StartDate is the first announcement date of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last announcement date of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Period is the report period, the last day of a quarter, formatted as YYYYMMDD.
	Period string `json:"period,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockFinancialAuditParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("fina_audit: ts_code is required")
	}
	if !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("fina_audit: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(StockFinancialAuditAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDate(StockFinancialAuditAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockFinancialAuditAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if err := validateDate(StockFinancialAuditAPIName, "period", p.Period); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockFinancialAuditFields, field) {
			return fmt.Errorf("fina_audit: unknown field %q", field)
		}
	}

	return nil
}

// StockFinancialAuditItem is one row of the fina_audit response.
type StockFinancialAuditItem struct {
	TSCode      string  `json:"ts_code"`
	AnnDate     string  `json:"ann_date"`
	EndDate     string  `json:"end_date"`
	AuditResult string  `json:"audit_result"`
	AuditFees   float64 `json:"audit_fees"`
	AuditAgency string  `json:"audit_agency"`
	AuditSign   string  `json:"audit_sign"`
}

// StockFinancialAuditList is a list of fina_audit rows.
type StockFinancialAuditList []*StockFinancialAuditItem

// FinancialAudit returns the audit opinions of the periodic financial reports
// of a listed company. The parameters select the stock, the announcement dates
// and the report periods to fetch, ts_code is required.
//
// API: fina_audit, see https://tushare.pro/document/2?doc_id=80.
// The API requires 2000 points. It documents no limit and offset, so the
// request is not paginated, and no frequency limit, so it falls back to the
// base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) FinancialAudit(ctx context.Context, params *StockFinancialAuditParams, opts ...*RequestOption) (StockFinancialAuditList, error) {
	if params == nil {
		params = &StockFinancialAuditParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockFinancialAuditAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockFinancialAuditList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
