package tushare

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Fields of the margin_mkt_m response.
const (
	StockMonthlyMarginMarketStatisticsFieldMonth          = "month"
	StockMonthlyMarginMarketStatisticsFieldTgtSecCnt      = "tgt_sec_cnt"
	StockMonthlyMarginMarketStatisticsFieldRzmre          = "rzmre"
	StockMonthlyMarginMarketStatisticsFieldRqMreAmt       = "rq_mre_amt"
	StockMonthlyMarginMarketStatisticsFieldRzrqMreAmt     = "rzrq_mre_amt"
	StockMonthlyMarginMarketStatisticsFieldRzye           = "rzye"
	StockMonthlyMarginMarketStatisticsFieldRqye           = "rqye"
	StockMonthlyMarginMarketStatisticsFieldRzrqye         = "rzrqye"
	StockMonthlyMarginMarketStatisticsFieldBrokerCnt      = "broker_cnt"
	StockMonthlyMarginMarketStatisticsFieldDeptCnt        = "dept_cnt"
	StockMonthlyMarginMarketStatisticsFieldEndAcctCnt     = "end_acct_cnt"
	StockMonthlyMarginMarketStatisticsFieldNewAcctCnt     = "new_acct_cnt"
	StockMonthlyMarginMarketStatisticsFieldMarginStkVal   = "margin_stk_val"
	StockMonthlyMarginMarketStatisticsFieldMarginBondFund = "margin_bond_fund"
	StockMonthlyMarginMarketStatisticsFieldMarginSecVal   = "margin_sec_val"
	StockMonthlyMarginMarketStatisticsFieldMarginCash     = "margin_cash"
	StockMonthlyMarginMarketStatisticsFieldMarginOtherVal = "margin_other_val"
	StockMonthlyMarginMarketStatisticsFieldMarginTotalVal = "margin_total_val"
	StockMonthlyMarginMarketStatisticsFieldAvgMaintRatio  = "avg_maint_ratio"
)

// Values accepted by the margin_mkt_m API.
var StockMonthlyMarginMarketStatisticsFields = []string{
	StockMonthlyMarginMarketStatisticsFieldMonth,
	StockMonthlyMarginMarketStatisticsFieldTgtSecCnt,
	StockMonthlyMarginMarketStatisticsFieldRzmre,
	StockMonthlyMarginMarketStatisticsFieldRqMreAmt,
	StockMonthlyMarginMarketStatisticsFieldRzrqMreAmt,
	StockMonthlyMarginMarketStatisticsFieldRzye,
	StockMonthlyMarginMarketStatisticsFieldRqye,
	StockMonthlyMarginMarketStatisticsFieldRzrqye,
	StockMonthlyMarginMarketStatisticsFieldBrokerCnt,
	StockMonthlyMarginMarketStatisticsFieldDeptCnt,
	StockMonthlyMarginMarketStatisticsFieldEndAcctCnt,
	StockMonthlyMarginMarketStatisticsFieldNewAcctCnt,
	StockMonthlyMarginMarketStatisticsFieldMarginStkVal,
	StockMonthlyMarginMarketStatisticsFieldMarginBondFund,
	StockMonthlyMarginMarketStatisticsFieldMarginSecVal,
	StockMonthlyMarginMarketStatisticsFieldMarginCash,
	StockMonthlyMarginMarketStatisticsFieldMarginOtherVal,
	StockMonthlyMarginMarketStatisticsFieldMarginTotalVal,
	StockMonthlyMarginMarketStatisticsFieldAvgMaintRatio,
}

// StockMonthlyMarginMarketStatisticsAPIName is the name of the margin_mkt_m API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockMonthlyMarginMarketStatisticsAPIName = "margin_mkt_m"

// stockMonthlyMarginMarketStatisticsMonthPattern matches a month formatted as
// YYYYMM with a month between 01 and 12.
var stockMonthlyMarginMarketStatisticsMonthPattern = regexp.MustCompile(`^\d{4}(0[1-9]|1[0-2])$`)

// StockMonthlyMarginMarketStatisticsParams holds the input parameters of the margin_mkt_m API.
// Every parameter is optional.
type StockMonthlyMarginMarketStatisticsParams struct {
	// Month is the month of the statistics, formatted as YYYYMM.
	Month string `json:"month,omitempty"`
	// StartMonth is the first month of the range, formatted as YYYYMM.
	StartMonth string `json:"start_month,omitempty"`
	// EndMonth is the last month of the range, formatted as YYYYMM.
	EndMonth string `json:"end_month,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockMonthlyMarginMarketStatisticsParams) validate() error {
	if p.Month != "" && !stockMonthlyMarginMarketStatisticsMonthPattern.MatchString(p.Month) {
		return fmt.Errorf("margin_mkt_m: invalid month %q, expected YYYYMM", p.Month)
	}
	if p.StartMonth != "" && !stockMonthlyMarginMarketStatisticsMonthPattern.MatchString(p.StartMonth) {
		return fmt.Errorf("margin_mkt_m: invalid start_month %q, expected YYYYMM", p.StartMonth)
	}
	if p.EndMonth != "" && !stockMonthlyMarginMarketStatisticsMonthPattern.MatchString(p.EndMonth) {
		return fmt.Errorf("margin_mkt_m: invalid end_month %q, expected YYYYMM", p.EndMonth)
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockMonthlyMarginMarketStatisticsFields, field) {
			return fmt.Errorf("margin_mkt_m: unknown field %q", field)
		}
	}

	return nil
}

// StockMonthlyMarginMarketStatisticsItem is one row of the margin_mkt_m response.
type StockMonthlyMarginMarketStatisticsItem struct {
	Month          string  `json:"month"`
	TgtSecCnt      string  `json:"tgt_sec_cnt"`
	Rzmre          float64 `json:"rzmre"`
	RqMreAmt       float64 `json:"rq_mre_amt"`
	RzrqMreAmt     float64 `json:"rzrq_mre_amt"`
	Rzye           float64 `json:"rzye"`
	Rqye           float64 `json:"rqye"`
	Rzrqye         float64 `json:"rzrqye"`
	BrokerCnt      string  `json:"broker_cnt"`
	DeptCnt        string  `json:"dept_cnt"`
	EndAcctCnt     float64 `json:"end_acct_cnt"`
	NewAcctCnt     float64 `json:"new_acct_cnt"`
	MarginStkVal   float64 `json:"margin_stk_val"`
	MarginBondFund float64 `json:"margin_bond_fund"`
	MarginSecVal   float64 `json:"margin_sec_val"`
	MarginCash     float64 `json:"margin_cash"`
	MarginOtherVal float64 `json:"margin_other_val"`
	MarginTotalVal float64 `json:"margin_total_val"`
	AvgMaintRatio  float64 `json:"avg_maint_ratio"`
}

// StockMonthlyMarginMarketStatisticsList is a list of margin_mkt_m rows.
type StockMonthlyMarginMarketStatisticsList []*StockMonthlyMarginMarketStatisticsItem

// MonthlyMarginMarketStatistics returns the monthly market indicators of the
// margin trading of the Shanghai and the Shenzhen exchanges, the data
// starts in January 2012.
//
// API: margin_mkt_m, see https://tushare.pro/document/2?doc_id=540.
// The API requires 6000 points. It documents no limit and offset, so the
// request is not paginated, and no frequency limit, so it falls back to the
// base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) MonthlyMarginMarketStatistics(ctx context.Context, params *StockMonthlyMarginMarketStatisticsParams, opts ...*RequestOption) (StockMonthlyMarginMarketStatisticsList, error) {
	if params == nil {
		params = &StockMonthlyMarginMarketStatisticsParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockMonthlyMarginMarketStatisticsAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockMonthlyMarginMarketStatisticsList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
