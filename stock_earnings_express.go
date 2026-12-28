package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the express response.
const (
	StockEarningsExpressFieldTSCode                = "ts_code"
	StockEarningsExpressFieldAnnDate               = "ann_date"
	StockEarningsExpressFieldEndDate               = "end_date"
	StockEarningsExpressFieldRevenue               = "revenue"
	StockEarningsExpressFieldOperateProfit         = "operate_profit"
	StockEarningsExpressFieldTotalProfit           = "total_profit"
	StockEarningsExpressFieldNIncome               = "n_income"
	StockEarningsExpressFieldTotalAssets           = "total_assets"
	StockEarningsExpressFieldTotalHldrEqyExcMinInt = "total_hldr_eqy_exc_min_int"
	StockEarningsExpressFieldDilutedEPS            = "diluted_eps"
	StockEarningsExpressFieldDilutedROE            = "diluted_roe"
	StockEarningsExpressFieldYoyNetProfit          = "yoy_net_profit"
	StockEarningsExpressFieldBPS                   = "bps"
	StockEarningsExpressFieldYoySales              = "yoy_sales"
	StockEarningsExpressFieldYoyOp                 = "yoy_op"
	StockEarningsExpressFieldYoyTp                 = "yoy_tp"
	StockEarningsExpressFieldYoyDeduNp             = "yoy_dedu_np"
	StockEarningsExpressFieldYoyEPS                = "yoy_eps"
	StockEarningsExpressFieldYoyROE                = "yoy_roe"
	StockEarningsExpressFieldGrowthAssets          = "growth_assets"
	StockEarningsExpressFieldYoyEquity             = "yoy_equity"
	StockEarningsExpressFieldGrowthBPS             = "growth_bps"
	StockEarningsExpressFieldOrLastYear            = "or_last_year"
	StockEarningsExpressFieldOpLastYear            = "op_last_year"
	StockEarningsExpressFieldTpLastYear            = "tp_last_year"
	StockEarningsExpressFieldNpLastYear            = "np_last_year"
	StockEarningsExpressFieldEPSLastYear           = "eps_last_year"
	StockEarningsExpressFieldOpenNetAssets         = "open_net_assets"
	StockEarningsExpressFieldOpenBPS               = "open_bps"
	StockEarningsExpressFieldPerfSummary           = "perf_summary"
	StockEarningsExpressFieldIsAudit               = "is_audit"
	StockEarningsExpressFieldRemark                = "remark"
)

// Values accepted by the express API.
var stockEarningsExpressFields = []string{
	StockEarningsExpressFieldTSCode,
	StockEarningsExpressFieldAnnDate,
	StockEarningsExpressFieldEndDate,
	StockEarningsExpressFieldRevenue,
	StockEarningsExpressFieldOperateProfit,
	StockEarningsExpressFieldTotalProfit,
	StockEarningsExpressFieldNIncome,
	StockEarningsExpressFieldTotalAssets,
	StockEarningsExpressFieldTotalHldrEqyExcMinInt,
	StockEarningsExpressFieldDilutedEPS,
	StockEarningsExpressFieldDilutedROE,
	StockEarningsExpressFieldYoyNetProfit,
	StockEarningsExpressFieldBPS,
	StockEarningsExpressFieldYoySales,
	StockEarningsExpressFieldYoyOp,
	StockEarningsExpressFieldYoyTp,
	StockEarningsExpressFieldYoyDeduNp,
	StockEarningsExpressFieldYoyEPS,
	StockEarningsExpressFieldYoyROE,
	StockEarningsExpressFieldGrowthAssets,
	StockEarningsExpressFieldYoyEquity,
	StockEarningsExpressFieldGrowthBPS,
	StockEarningsExpressFieldOrLastYear,
	StockEarningsExpressFieldOpLastYear,
	StockEarningsExpressFieldTpLastYear,
	StockEarningsExpressFieldNpLastYear,
	StockEarningsExpressFieldEPSLastYear,
	StockEarningsExpressFieldOpenNetAssets,
	StockEarningsExpressFieldOpenBPS,
	StockEarningsExpressFieldPerfSummary,
	StockEarningsExpressFieldIsAudit,
	StockEarningsExpressFieldRemark,
}

// stockEarningsExpressAPIName is the name of the express API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockEarningsExpressAPIName = "express"

// StockEarningsExpressParams holds the input parameters of the express API.
// TSCode is required.
type StockEarningsExpressParams struct {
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
func (p *StockEarningsExpressParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("express: ts_code is required")
	}
	if !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("express: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(stockEarningsExpressAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDate(stockEarningsExpressAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockEarningsExpressAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if err := validateDate(stockEarningsExpressAPIName, "period", p.Period); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockEarningsExpressFields, field) {
			return fmt.Errorf("express: unknown field %q", field)
		}
	}

	return nil
}

// StockEarningsExpressItem is one row of the express response.
type StockEarningsExpressItem struct {
	TSCode                string  `json:"ts_code"`
	AnnDate               string  `json:"ann_date"`
	EndDate               string  `json:"end_date"`
	Revenue               float64 `json:"revenue"`
	OperateProfit         float64 `json:"operate_profit"`
	TotalProfit           float64 `json:"total_profit"`
	NIncome               float64 `json:"n_income"`
	TotalAssets           float64 `json:"total_assets"`
	TotalHldrEqyExcMinInt float64 `json:"total_hldr_eqy_exc_min_int"`
	DilutedEPS            float64 `json:"diluted_eps"`
	DilutedROE            float64 `json:"diluted_roe"`
	YoyNetProfit          float64 `json:"yoy_net_profit"`
	BPS                   float64 `json:"bps"`
	YoySales              float64 `json:"yoy_sales"`
	YoyOp                 float64 `json:"yoy_op"`
	YoyTp                 float64 `json:"yoy_tp"`
	YoyDeduNp             float64 `json:"yoy_dedu_np"`
	YoyEPS                float64 `json:"yoy_eps"`
	YoyROE                float64 `json:"yoy_roe"`
	GrowthAssets          float64 `json:"growth_assets"`
	YoyEquity             float64 `json:"yoy_equity"`
	GrowthBPS             float64 `json:"growth_bps"`
	OrLastYear            float64 `json:"or_last_year"`
	OpLastYear            float64 `json:"op_last_year"`
	TpLastYear            float64 `json:"tp_last_year"`
	NpLastYear            float64 `json:"np_last_year"`
	EPSLastYear           float64 `json:"eps_last_year"`
	OpenNetAssets         float64 `json:"open_net_assets"`
	OpenBPS               float64 `json:"open_bps"`
	PerfSummary           string  `json:"perf_summary"`
	IsAudit               int     `json:"is_audit"`
	Remark                string  `json:"remark"`
}

// StockEarningsExpressList is a list of express rows.
type StockEarningsExpressList []*StockEarningsExpressItem

// EarningsExpress returns the earnings express reports of a listed company.
// The parameters select the stock, the announcement dates and the report
// periods to fetch, ts_code is required.
//
// API: express, see https://tushare.pro/document/2?doc_id=46.
// The API requires 2000 points and only returns the history of a single stock,
// the reports of a whole quarter are fetched with the express_vip API. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) EarningsExpress(ctx context.Context, params *StockEarningsExpressParams, opts ...*RequestOption) (StockEarningsExpressList, error) {
	if params == nil {
		params = &StockEarningsExpressParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockEarningsExpressAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockEarningsExpressList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
