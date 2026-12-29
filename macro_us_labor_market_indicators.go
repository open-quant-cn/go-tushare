package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the us_unemployment response.
const (
	USLaborMarketIndicatorsFieldTradeDate = "trade_date"
	USLaborMarketIndicatorsFieldCategory  = "category"
	USLaborMarketIndicatorsFieldFrequency = "frequency"
	USLaborMarketIndicatorsFieldUnit      = "unit"
	USLaborMarketIndicatorsFieldValue     = "value"
)

// Values accepted by the us_unemployment API.
var usLaborMarketIndicatorsFields = []string{
	USLaborMarketIndicatorsFieldTradeDate,
	USLaborMarketIndicatorsFieldCategory,
	USLaborMarketIndicatorsFieldFrequency,
	USLaborMarketIndicatorsFieldUnit,
	USLaborMarketIndicatorsFieldValue,
}

// usLaborMarketIndicatorsAPIName is the name of the us_unemployment API, it also keys the
// rate limit declared by the API in apiRateLimits.
const usLaborMarketIndicatorsAPIName = "us_unemployment"

// USLaborMarketIndicatorsParams holds the input parameters of the us_unemployment API.
// Every parameter is optional.
type USLaborMarketIndicatorsParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *USLaborMarketIndicatorsParams) validate() error {
	if err := validateDate(usLaborMarketIndicatorsAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(usLaborMarketIndicatorsAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(usLaborMarketIndicatorsAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(usLaborMarketIndicatorsFields, field) {
			return fmt.Errorf("us_unemployment: unknown field %q", field)
		}
	}

	return nil
}

// USLaborMarketIndicatorsItem is one row of the us_unemployment response.
type USLaborMarketIndicatorsItem struct {
	TradeDate string  `json:"trade_date"`
	Category  string  `json:"category"`
	Frequency string  `json:"frequency"`
	Unit      string  `json:"unit"`
	Value     float64 `json:"value"`
}

// USLaborMarketIndicatorsList is a list of us_unemployment rows.
type USLaborMarketIndicatorsList []*USLaborMarketIndicatorsItem

// USLaborMarketIndicators returns the labor market indicators of the United
// States published by the Bureau of Labor Statistics.
//
// API: us_unemployment, see https://tushare.pro/document/2?doc_id=526.
// The API requires 5000 points and returns at most 300 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) USLaborMarketIndicators(ctx context.Context, params *USLaborMarketIndicatorsParams, opts ...*RequestOption) (USLaborMarketIndicatorsList, error) {
	if params == nil {
		params = &USLaborMarketIndicatorsParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: usLaborMarketIndicatorsAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(USLaborMarketIndicatorsList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
