package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Fields of the opt_mkt_m response.
const (
	OptionMonthlyTradingReportFieldTSCode          = "ts_code"
	OptionMonthlyTradingReportFieldMonth           = "month"
	OptionMonthlyTradingReportFieldUnderlyingName  = "underlying_name"
	OptionMonthlyTradingReportFieldExchange        = "exchange"
	OptionMonthlyTradingReportFieldContractNum     = "contract_num"
	OptionMonthlyTradingReportFieldTotalAmount     = "total_amount"
	OptionMonthlyTradingReportFieldTotalVol        = "total_vol"
	OptionMonthlyTradingReportFieldCallVol         = "call_vol"
	OptionMonthlyTradingReportFieldPutVol          = "put_vol"
	OptionMonthlyTradingReportFieldPutCallVolRatio = "put_call_vol_ratio"
	OptionMonthlyTradingReportFieldOITotal         = "oi_total"
	OptionMonthlyTradingReportFieldOICall          = "oi_call"
	OptionMonthlyTradingReportFieldOIPut           = "oi_put"
	OptionMonthlyTradingReportFieldPutCallOIRatio  = "put_call_oi_ratio"
)

// Values accepted by the opt_mkt_m API.
var (
	OptionMonthlyTradingReportExchanges = []Exchange{ExchangeSSE, ExchangeSZSE}
	OptionMonthlyTradingReportFields    = []string{
		OptionMonthlyTradingReportFieldTSCode,
		OptionMonthlyTradingReportFieldMonth,
		OptionMonthlyTradingReportFieldUnderlyingName,
		OptionMonthlyTradingReportFieldExchange,
		OptionMonthlyTradingReportFieldContractNum,
		OptionMonthlyTradingReportFieldTotalAmount,
		OptionMonthlyTradingReportFieldTotalVol,
		OptionMonthlyTradingReportFieldCallVol,
		OptionMonthlyTradingReportFieldPutVol,
		OptionMonthlyTradingReportFieldPutCallVolRatio,
		OptionMonthlyTradingReportFieldOITotal,
		OptionMonthlyTradingReportFieldOICall,
		OptionMonthlyTradingReportFieldOIPut,
		OptionMonthlyTradingReportFieldPutCallOIRatio,
	}
)

// OptionMonthlyTradingReportAPIName is the name of the opt_mkt_m API, it also keys the
// rate limit declared by the API in apiRateLimits.
const OptionMonthlyTradingReportAPIName = "opt_mkt_m"

// optionMonthlyTradingReportMonthLayout is the layout of the month parameters
// of the opt_mkt_m API, months are formatted as YYYYMM.
const optionMonthlyTradingReportMonthLayout = "200601"

// validateOptionMonthlyTradingReportMonth checks that a month parameter of the
// opt_mkt_m API is empty or a real month formatted as YYYYMM.
func validateOptionMonthlyTradingReportMonth(name, value string) error {
	if value == "" {
		return nil
	}
	if _, err := time.Parse(optionMonthlyTradingReportMonthLayout, value); err != nil {
		return fmt.Errorf("opt_mkt_m: invalid %s %q, expected YYYYMM", name, value)
	}

	return nil
}

// OptionMonthlyTradingReportParams holds the input parameters of the
// opt_mkt_m API. Every parameter is optional.
type OptionMonthlyTradingReportParams struct {
	// Month is the month of the statistics, formatted as YYYYMM.
	Month string `json:"month,omitempty"`
	// TSCode is the code of the underlying.
	TSCode string `json:"ts_code,omitempty"`
	// Exchange is the exchange code of the underlyings.
	Exchange Exchange `json:"exchange,omitempty"`
	// StartMonth is the first month of the range, formatted as YYYYMM.
	StartMonth string `json:"start_month,omitempty"`
	// EndMonth is the last month of the range, formatted as YYYYMM.
	EndMonth string `json:"end_month,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *OptionMonthlyTradingReportParams) validate() error {
	if err := validateOptionMonthlyTradingReportMonth("month", p.Month); err != nil {
		return err
	}
	if p.Exchange != "" && !slices.Contains(OptionMonthlyTradingReportExchanges, p.Exchange) {
		return fmt.Errorf("opt_mkt_m: invalid exchange %q", p.Exchange)
	}
	if err := validateOptionMonthlyTradingReportMonth("start_month", p.StartMonth); err != nil {
		return err
	}
	if err := validateOptionMonthlyTradingReportMonth("end_month", p.EndMonth); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(OptionMonthlyTradingReportFields, field) {
			return fmt.Errorf("opt_mkt_m: unknown field %q", field)
		}
	}

	return nil
}

// OptionMonthlyTradingReportItem is one row of the opt_mkt_m response.
type OptionMonthlyTradingReportItem struct {
	TSCode          string   `json:"ts_code"`
	Month           string   `json:"month"`
	UnderlyingName  string   `json:"underlying_name"`
	Exchange        Exchange `json:"exchange"`
	ContractNum     string   `json:"contract_num"`
	TotalAmount     float64  `json:"total_amount"`
	TotalVol        float64  `json:"total_vol"`
	CallVol         float64  `json:"call_vol"`
	PutVol          float64  `json:"put_vol"`
	PutCallVolRatio float64  `json:"put_call_vol_ratio"`
	OITotal         float64  `json:"oi_total"`
	OICall          float64  `json:"oi_call"`
	OIPut           float64  `json:"oi_put"`
	PutCallOIRatio  float64  `json:"put_call_oi_ratio"`
}

// OptionMonthlyTradingReportList is a list of opt_mkt_m rows.
type OptionMonthlyTradingReportList []*OptionMonthlyTradingReportItem

// OptionMonthlyTradingReport returns the monthly trading and open interest
// statistics of the option underlyings of the Shanghai and Shenzhen markets,
// the data starts in February 2015.
//
// API: opt_mkt_m, see https://tushare.pro/document/2?doc_id=545.
// The API requires 6000 points and returns at most 100 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *OptionsAPI) OptionMonthlyTradingReport(ctx context.Context, params *OptionMonthlyTradingReportParams, opts ...*RequestOption) (OptionMonthlyTradingReportList, error) {
	if params == nil {
		params = &OptionMonthlyTradingReportParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: OptionMonthlyTradingReportAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(OptionMonthlyTradingReportList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
