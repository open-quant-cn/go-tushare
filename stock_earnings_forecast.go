package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the forecast response.
const (
	StockEarningsForecastFieldTSCode        = "ts_code"
	StockEarningsForecastFieldAnnDate       = "ann_date"
	StockEarningsForecastFieldEndDate       = "end_date"
	StockEarningsForecastFieldType          = "type"
	StockEarningsForecastFieldPChangeMin    = "p_change_min"
	StockEarningsForecastFieldPChangeMax    = "p_change_max"
	StockEarningsForecastFieldNetProfitMin  = "net_profit_min"
	StockEarningsForecastFieldNetProfitMax  = "net_profit_max"
	StockEarningsForecastFieldLastParentNet = "last_parent_net"
	StockEarningsForecastFieldFirstAnnDate  = "first_ann_date"
	StockEarningsForecastFieldSummary       = "summary"
	StockEarningsForecastFieldChangeReason  = "change_reason"
)

// Values accepted by the forecast API.
var stockEarningsForecastFields = []string{
	StockEarningsForecastFieldTSCode,
	StockEarningsForecastFieldAnnDate,
	StockEarningsForecastFieldEndDate,
	StockEarningsForecastFieldType,
	StockEarningsForecastFieldPChangeMin,
	StockEarningsForecastFieldPChangeMax,
	StockEarningsForecastFieldNetProfitMin,
	StockEarningsForecastFieldNetProfitMax,
	StockEarningsForecastFieldLastParentNet,
	StockEarningsForecastFieldFirstAnnDate,
	StockEarningsForecastFieldSummary,
	StockEarningsForecastFieldChangeReason,
}

// stockEarningsForecastAPIName is the name of the forecast API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockEarningsForecastAPIName = "forecast"

// StockEarningsForecastType is the type of an earnings forecast.
type StockEarningsForecastType string

// Values accepted by the type parameter of the forecast API.
const (
	StockEarningsForecastTypePreIncrease     StockEarningsForecastType = "预增"
	StockEarningsForecastTypePreDecrease     StockEarningsForecastType = "预减"
	StockEarningsForecastTypeTurnProfit      StockEarningsForecastType = "扭亏"
	StockEarningsForecastTypeFirstLoss       StockEarningsForecastType = "首亏"
	StockEarningsForecastTypeContinuedLoss   StockEarningsForecastType = "续亏"
	StockEarningsForecastTypeContinuedProfit StockEarningsForecastType = "续盈"
	StockEarningsForecastTypeSlightIncrease  StockEarningsForecastType = "略增"
	StockEarningsForecastTypeSlightDecrease  StockEarningsForecastType = "略减"
)

// stockEarningsForecastTypes are the forecast types accepted by the forecast API.
var stockEarningsForecastTypes = []StockEarningsForecastType{
	StockEarningsForecastTypePreIncrease,
	StockEarningsForecastTypePreDecrease,
	StockEarningsForecastTypeTurnProfit,
	StockEarningsForecastTypeFirstLoss,
	StockEarningsForecastTypeContinuedLoss,
	StockEarningsForecastTypeContinuedProfit,
	StockEarningsForecastTypeSlightIncrease,
	StockEarningsForecastTypeSlightDecrease,
}

// StockEarningsForecastParams holds the input parameters of the forecast API.
// TSCode or AnnDate is required.
type StockEarningsForecastParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas, required when AnnDate is empty.
	TSCode string `json:"ts_code,omitempty"`
	// AnnDate is the announcement date, formatted as YYYYMMDD, required when TSCode is empty.
	AnnDate string `json:"ann_date,omitempty"`
	// StartDate is the first announcement date of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last announcement date of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Period is the report period, the last day of a quarter, formatted as YYYYMMDD.
	Period string `json:"period,omitempty"`
	// Type selects the type of the forecast.
	Type StockEarningsForecastType `json:"type,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockEarningsForecastParams) validate() error {
	if p.TSCode == "" && p.AnnDate == "" {
		return fmt.Errorf("forecast: ts_code or ann_date is required")
	}
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("forecast: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(stockEarningsForecastAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDate(stockEarningsForecastAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockEarningsForecastAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if err := validateDate(stockEarningsForecastAPIName, "period", p.Period); err != nil {
		return err
	}
	if p.Type != "" && !slices.Contains(stockEarningsForecastTypes, p.Type) {
		return fmt.Errorf("forecast: invalid type %q", p.Type)
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockEarningsForecastFields, field) {
			return fmt.Errorf("forecast: unknown field %q", field)
		}
	}

	return nil
}

// StockEarningsForecastItem is one row of the forecast response.
type StockEarningsForecastItem struct {
	TSCode        string                    `json:"ts_code"`
	AnnDate       string                    `json:"ann_date"`
	EndDate       string                    `json:"end_date"`
	Type          StockEarningsForecastType `json:"type"`
	PChangeMin    float64                   `json:"p_change_min"`
	PChangeMax    float64                   `json:"p_change_max"`
	NetProfitMin  float64                   `json:"net_profit_min"`
	NetProfitMax  float64                   `json:"net_profit_max"`
	LastParentNet float64                   `json:"last_parent_net"`
	FirstAnnDate  string                    `json:"first_ann_date"`
	Summary       string                    `json:"summary"`
	ChangeReason  string                    `json:"change_reason"`
}

// StockEarningsForecastList is a list of forecast rows.
type StockEarningsForecastList []*StockEarningsForecastItem

// EarningsForecast returns the earnings forecasts of a listed company. The
// parameters select the stock or the announcement date, the announcement
// dates and the report periods to fetch, ts_code or ann_date is required.
//
// API: forecast, see https://tushare.pro/document/2?doc_id=45.
// The API requires 2000 points, is updated between 20:00 and 21:00 every day
// and returns at most 3500 rows per request. It only returns the history of a
// single stock, the forecasts of a whole quarter are fetched with the
// forecast_vip API. It documents no limit and offset, so the request is not
// paginated, and no frequency limit, so it falls back to the base rate limit
// of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) EarningsForecast(ctx context.Context, params *StockEarningsForecastParams, opts ...*RequestOption) (StockEarningsForecastList, error) {
	if params == nil {
		params = &StockEarningsForecastParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockEarningsForecastAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockEarningsForecastList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
