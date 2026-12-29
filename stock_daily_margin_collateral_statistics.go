package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the margin_coll response.
const (
	StockDailyMarginCollateralStatisticsFieldTradeDate = "trade_date"
	StockDailyMarginCollateralStatisticsFieldTSCode    = "ts_code"
	StockDailyMarginCollateralStatisticsFieldSeqNo     = "seq_no"
	StockDailyMarginCollateralStatisticsFieldName      = "name"
	StockDailyMarginCollateralStatisticsFieldPreQty    = "pre_qty"
	StockDailyMarginCollateralStatisticsFieldChangeQty = "change_qty"
	StockDailyMarginCollateralStatisticsFieldQty       = "qty"
	StockDailyMarginCollateralStatisticsFieldGuarMcap  = "guar_mcap"
	StockDailyMarginCollateralStatisticsFieldTotalMcap = "total_mcap"
	StockDailyMarginCollateralStatisticsFieldGuarRatio = "guar_ratio"
)

// Values accepted by the margin_coll API.
var stockDailyMarginCollateralStatisticsFields = []string{
	StockDailyMarginCollateralStatisticsFieldTradeDate,
	StockDailyMarginCollateralStatisticsFieldTSCode,
	StockDailyMarginCollateralStatisticsFieldSeqNo,
	StockDailyMarginCollateralStatisticsFieldName,
	StockDailyMarginCollateralStatisticsFieldPreQty,
	StockDailyMarginCollateralStatisticsFieldChangeQty,
	StockDailyMarginCollateralStatisticsFieldQty,
	StockDailyMarginCollateralStatisticsFieldGuarMcap,
	StockDailyMarginCollateralStatisticsFieldTotalMcap,
	StockDailyMarginCollateralStatisticsFieldGuarRatio,
}

// stockDailyMarginCollateralStatisticsAPIName is the name of the margin_coll API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockDailyMarginCollateralStatisticsAPIName = "margin_coll"

// StockDailyMarginCollateralStatisticsParams holds the input parameters of the margin_coll API.
// TSCode is required.
type StockDailyMarginCollateralStatisticsParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockDailyMarginCollateralStatisticsParams) validate() error {
	if err := validateDate(stockDailyMarginCollateralStatisticsAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if p.TSCode == "" {
		return fmt.Errorf("margin_coll: ts_code is required")
	}
	if !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("margin_coll: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(stockDailyMarginCollateralStatisticsAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockDailyMarginCollateralStatisticsAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockDailyMarginCollateralStatisticsFields, field) {
			return fmt.Errorf("margin_coll: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyMarginCollateralStatisticsItem is one row of the margin_coll response.
type StockDailyMarginCollateralStatisticsItem struct {
	TradeDate string  `json:"trade_date"`
	TSCode    string  `json:"ts_code"`
	SeqNo     int     `json:"seq_no"`
	Name      string  `json:"name"`
	PreQty    float64 `json:"pre_qty"`
	ChangeQty float64 `json:"change_qty"`
	Qty       float64 `json:"qty"`
	GuarMcap  float64 `json:"guar_mcap"`
	TotalMcap float64 `json:"total_mcap"`
	GuarRatio float64 `json:"guar_ratio"`
}

// StockDailyMarginCollateralStatisticsList is a list of margin_coll rows.
type StockDailyMarginCollateralStatisticsList []*StockDailyMarginCollateralStatisticsItem

// DailyMarginCollateralStatistics returns the daily collateral statistics of
// the margin trading of the whole market, the data starts in April 2015.
//
// API: margin_coll, see https://tushare.pro/document/2?doc_id=541.
// The API requires 6000 points and returns at most 6000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyMarginCollateralStatistics(ctx context.Context, params *StockDailyMarginCollateralStatisticsParams, opts ...*RequestOption) (StockDailyMarginCollateralStatisticsList, error) {
	if params == nil {
		params = &StockDailyMarginCollateralStatisticsParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockDailyMarginCollateralStatisticsAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyMarginCollateralStatisticsList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
