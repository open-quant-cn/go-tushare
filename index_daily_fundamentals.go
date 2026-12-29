package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the index_dailybasic response.
const (
	IndexDailyFundamentalsFieldTSCode        = "ts_code"
	IndexDailyFundamentalsFieldTradeDate     = "trade_date"
	IndexDailyFundamentalsFieldTotalMV       = "total_mv"
	IndexDailyFundamentalsFieldFloatMV       = "float_mv"
	IndexDailyFundamentalsFieldTotalShare    = "total_share"
	IndexDailyFundamentalsFieldFloatShare    = "float_share"
	IndexDailyFundamentalsFieldFreeShare     = "free_share"
	IndexDailyFundamentalsFieldTurnoverRate  = "turnover_rate"
	IndexDailyFundamentalsFieldTurnoverRateF = "turnover_rate_f"
	IndexDailyFundamentalsFieldPE            = "pe"
	IndexDailyFundamentalsFieldPETtm         = "pe_ttm"
	IndexDailyFundamentalsFieldPB            = "pb"
)

// Values accepted by the index_dailybasic API.
var indexDailyFundamentalsFields = []string{
	IndexDailyFundamentalsFieldTSCode,
	IndexDailyFundamentalsFieldTradeDate,
	IndexDailyFundamentalsFieldTotalMV,
	IndexDailyFundamentalsFieldFloatMV,
	IndexDailyFundamentalsFieldTotalShare,
	IndexDailyFundamentalsFieldFloatShare,
	IndexDailyFundamentalsFieldFreeShare,
	IndexDailyFundamentalsFieldTurnoverRate,
	IndexDailyFundamentalsFieldTurnoverRateF,
	IndexDailyFundamentalsFieldPE,
	IndexDailyFundamentalsFieldPETtm,
	IndexDailyFundamentalsFieldPB,
}

// indexDailyFundamentalsAPIName is the name of the index_dailybasic API, it also keys the
// rate limit declared by the API in apiRateLimits.
const indexDailyFundamentalsAPIName = "index_dailybasic"

// IndexDailyFundamentalsParams holds the input parameters of the index_dailybasic API.
// Every parameter is optional.
type IndexDailyFundamentalsParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// TSCode is the TS index code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *IndexDailyFundamentalsParams) validate() error {
	if err := validateDate(indexDailyFundamentalsAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("index_dailybasic: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(indexDailyFundamentalsAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(indexDailyFundamentalsAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(indexDailyFundamentalsFields, field) {
			return fmt.Errorf("index_dailybasic: unknown field %q", field)
		}
	}

	return nil
}

// IndexDailyFundamentalsItem is one row of the index_dailybasic response.
type IndexDailyFundamentalsItem struct {
	TSCode        string  `json:"ts_code"`
	TradeDate     string  `json:"trade_date"`
	TotalMV       float64 `json:"total_mv"`
	FloatMV       float64 `json:"float_mv"`
	TotalShare    float64 `json:"total_share"`
	FloatShare    float64 `json:"float_share"`
	FreeShare     float64 `json:"free_share"`
	TurnoverRate  float64 `json:"turnover_rate"`
	TurnoverRateF float64 `json:"turnover_rate_f"`
	PE            float64 `json:"pe"`
	PETtm         float64 `json:"pe_ttm"`
	PB            float64 `json:"pb"`
}

// IndexDailyFundamentalsList is a list of index_dailybasic rows.
type IndexDailyFundamentalsList []*IndexDailyFundamentalsItem

// DailyFundamentals returns the daily indicators of the main indexes, the
// data starts in January 2004.
//
// API: index_dailybasic, see https://tushare.pro/document/2?doc_id=128.
// The API requires 2000 points. It documents no limit and offset, so the
// request is not paginated, and no frequency limit, so it falls back to the
// base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *IndexAPI) DailyFundamentals(ctx context.Context, params *IndexDailyFundamentalsParams, opts ...*RequestOption) (IndexDailyFundamentalsList, error) {
	if params == nil {
		params = &IndexDailyFundamentalsParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: indexDailyFundamentalsAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(IndexDailyFundamentalsList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
