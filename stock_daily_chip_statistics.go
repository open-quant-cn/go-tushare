package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the cyq_perf response.
const (
	StockDailyChipStatisticsFieldTSCode     = "ts_code"
	StockDailyChipStatisticsFieldTradeDate  = "trade_date"
	StockDailyChipStatisticsFieldHisLow     = "his_low"
	StockDailyChipStatisticsFieldHisHigh    = "his_high"
	StockDailyChipStatisticsFieldCost5pct   = "cost_5pct"
	StockDailyChipStatisticsFieldCost15pct  = "cost_15pct"
	StockDailyChipStatisticsFieldCost50pct  = "cost_50pct"
	StockDailyChipStatisticsFieldCost85pct  = "cost_85pct"
	StockDailyChipStatisticsFieldCost95pct  = "cost_95pct"
	StockDailyChipStatisticsFieldWeightAvg  = "weight_avg"
	StockDailyChipStatisticsFieldWinnerRate = "winner_rate"
)

// Values accepted by the cyq_perf API.
var stockDailyChipStatisticsFields = []string{
	StockDailyChipStatisticsFieldTSCode,
	StockDailyChipStatisticsFieldTradeDate,
	StockDailyChipStatisticsFieldHisLow,
	StockDailyChipStatisticsFieldHisHigh,
	StockDailyChipStatisticsFieldCost5pct,
	StockDailyChipStatisticsFieldCost15pct,
	StockDailyChipStatisticsFieldCost50pct,
	StockDailyChipStatisticsFieldCost85pct,
	StockDailyChipStatisticsFieldCost95pct,
	StockDailyChipStatisticsFieldWeightAvg,
	StockDailyChipStatisticsFieldWinnerRate,
}

// stockDailyChipStatisticsAPIName is the name of the cyq_perf API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockDailyChipStatisticsAPIName = "cyq_perf"

// stockDailyChipStatisticsPageSize is the number of rows of a page, the API returns at most
// 6000 rows per call.
const stockDailyChipStatisticsPageSize = 6000

// StockDailyChipStatisticsParams holds the input parameters of the cyq_perf API.
// TSCode is required.
type StockDailyChipStatisticsParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockDailyChipStatisticsParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("cyq_perf: ts_code is required")
	}
	if !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("cyq_perf: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(stockDailyChipStatisticsAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(stockDailyChipStatisticsAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockDailyChipStatisticsAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockDailyChipStatisticsFields, field) {
			return fmt.Errorf("cyq_perf: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyChipStatisticsItem is one row of the cyq_perf response.
type StockDailyChipStatisticsItem struct {
	TSCode     string  `json:"ts_code"`
	TradeDate  string  `json:"trade_date"`
	HisLow     float64 `json:"his_low"`
	HisHigh    float64 `json:"his_high"`
	Cost5pct   float64 `json:"cost_5pct"`
	Cost15pct  float64 `json:"cost_15pct"`
	Cost50pct  float64 `json:"cost_50pct"`
	Cost85pct  float64 `json:"cost_85pct"`
	Cost95pct  float64 `json:"cost_95pct"`
	WeightAvg  float64 `json:"weight_avg"`
	WinnerRate float64 `json:"winner_rate"`
}

// StockDailyChipStatisticsList is a list of cyq_perf rows.
type StockDailyChipStatisticsList []*StockDailyChipStatisticsItem

// stockDailyChipStatisticsRequestParams are the params of a cyq_perf page.
type stockDailyChipStatisticsRequestParams struct {
	*StockDailyChipStatisticsParams
	page
}

// DailyChipStatistics returns the average cost of the chips and the winning
// rate of the A shares, the data starts on 2018-02-01 and is updated
// between 18:00 and 19:00 every day.
//
// API: cyq_perf, see https://tushare.pro/document/2?doc_id=293.
// The API requires 5000 points, which allows 20000 requests per day, 10000
// points allow 200000 requests per day and 15000 points remove the limit on
// the total, every tier is declared in apiRateLimits and WithPoints selects
// the tier of the account. It returns at most 6000 rows per request and
// supports paging, the request is paginated with 6000 rows per page. It
// documents no requests per minute, so every page falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyChipStatistics(ctx context.Context, params *StockDailyChipStatisticsParams, opts ...*RequestOption) (StockDailyChipStatisticsList, error) {
	if params == nil {
		params = &StockDailyChipStatisticsParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName:  stockDailyChipStatisticsAPIName,
		Params:   &stockDailyChipStatisticsRequestParams{StockDailyChipStatisticsParams: params},
		Fields:   strings.Join(params.Fields, ","),
		Paginate: true,
		PageSize: stockDailyChipStatisticsPageSize,
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyChipStatisticsList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
