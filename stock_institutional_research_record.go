package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the stk_surv response.
const (
	StockInstitutionalResearchRecordFieldTSCode       = "ts_code"
	StockInstitutionalResearchRecordFieldName         = "name"
	StockInstitutionalResearchRecordFieldSurvDate     = "surv_date"
	StockInstitutionalResearchRecordFieldFundVisitors = "fund_visitors"
	StockInstitutionalResearchRecordFieldRecePlace    = "rece_place"
	StockInstitutionalResearchRecordFieldReceMode     = "rece_mode"
	StockInstitutionalResearchRecordFieldReceOrg      = "rece_org"
	StockInstitutionalResearchRecordFieldOrgType      = "org_type"
	StockInstitutionalResearchRecordFieldCompRece     = "comp_rece"
	StockInstitutionalResearchRecordFieldContent      = "content"
)

// Values accepted by the stk_surv API.
var stockInstitutionalResearchRecordFields = []string{
	StockInstitutionalResearchRecordFieldTSCode,
	StockInstitutionalResearchRecordFieldName,
	StockInstitutionalResearchRecordFieldSurvDate,
	StockInstitutionalResearchRecordFieldFundVisitors,
	StockInstitutionalResearchRecordFieldRecePlace,
	StockInstitutionalResearchRecordFieldReceMode,
	StockInstitutionalResearchRecordFieldReceOrg,
	StockInstitutionalResearchRecordFieldOrgType,
	StockInstitutionalResearchRecordFieldCompRece,
	StockInstitutionalResearchRecordFieldContent,
}

// stockInstitutionalResearchRecordAPIName is the name of the stk_surv API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockInstitutionalResearchRecordAPIName = "stk_surv"

// stockInstitutionalResearchRecordPageSize is the number of rows of a page, the API returns at most
// 400 rows per call.
const stockInstitutionalResearchRecordPageSize = 400

// StockInstitutionalResearchRecordParams holds the input parameters of the stk_surv API.
// Every parameter is optional.
type StockInstitutionalResearchRecordParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the day of the research, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first day of the research of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the research of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockInstitutionalResearchRecordParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("stk_surv: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(stockInstitutionalResearchRecordAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(stockInstitutionalResearchRecordAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockInstitutionalResearchRecordAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockInstitutionalResearchRecordFields, field) {
			return fmt.Errorf("stk_surv: unknown field %q", field)
		}
	}

	return nil
}

// StockInstitutionalResearchRecordItem is one row of the stk_surv response.
type StockInstitutionalResearchRecordItem struct {
	TSCode       string `json:"ts_code"`
	Name         string `json:"name"`
	SurvDate     string `json:"surv_date"`
	FundVisitors string `json:"fund_visitors"`
	RecePlace    string `json:"rece_place"`
	ReceMode     string `json:"rece_mode"`
	ReceOrg      string `json:"rece_org"`
	OrgType      string `json:"org_type"`
	CompRece     string `json:"comp_rece"`
	Content      string `json:"content"`
}

// StockInstitutionalResearchRecordList is a list of stk_surv rows.
type StockInstitutionalResearchRecordList []*StockInstitutionalResearchRecordItem

// stockInstitutionalResearchRecordRequestParams are the params of a stk_surv page.
type stockInstitutionalResearchRecordRequestParams struct {
	*StockInstitutionalResearchRecordParams
	page
}

// InstitutionalResearchRecord returns the records of the institutional
// research on the listed companies.
//
// API: stk_surv, see https://tushare.pro/document/2?doc_id=275.
// The API requires 5000 points and returns at most 400 rows per request, it
// supports paging, the request is paginated with 400 rows per page. It
// documents no requests per minute, so every page falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) InstitutionalResearchRecord(ctx context.Context, params *StockInstitutionalResearchRecordParams, opts ...*RequestOption) (StockInstitutionalResearchRecordList, error) {
	if params == nil {
		params = &StockInstitutionalResearchRecordParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName:  stockInstitutionalResearchRecordAPIName,
		Params:   &stockInstitutionalResearchRecordRequestParams{StockInstitutionalResearchRecordParams: params},
		Fields:   strings.Join(params.Fields, ","),
		Paginate: true,
		PageSize: stockInstitutionalResearchRecordPageSize,
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockInstitutionalResearchRecordList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
