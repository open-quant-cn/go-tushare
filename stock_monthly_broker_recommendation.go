package tushare

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Fields of the broker_recommend response.
const (
	StockMonthlyBrokerRecommendationFieldMonth  = "month"
	StockMonthlyBrokerRecommendationFieldBroker = "broker"
	StockMonthlyBrokerRecommendationFieldTSCode = "ts_code"
	StockMonthlyBrokerRecommendationFieldName   = "name"
)

// Values accepted by the broker_recommend API.
var stockMonthlyBrokerRecommendationFields = []string{
	StockMonthlyBrokerRecommendationFieldMonth,
	StockMonthlyBrokerRecommendationFieldBroker,
	StockMonthlyBrokerRecommendationFieldTSCode,
	StockMonthlyBrokerRecommendationFieldName,
}

// stockMonthlyBrokerRecommendationAPIName is the name of the broker_recommend API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockMonthlyBrokerRecommendationAPIName = "broker_recommend"

// stockMonthlyBrokerRecommendationMonthPattern matches a month formatted as
// YYYYMM with a month between 01 and 12.
var stockMonthlyBrokerRecommendationMonthPattern = regexp.MustCompile(`^\d{4}(0[1-9]|1[0-2])$`)

// StockMonthlyBrokerRecommendationParams holds the input parameters of the broker_recommend API.
// Month is required.
type StockMonthlyBrokerRecommendationParams struct {
	// Month is the month of the recommendations, formatted as YYYYMM.
	Month string `json:"month,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockMonthlyBrokerRecommendationParams) validate() error {
	if p.Month == "" {
		return fmt.Errorf("broker_recommend: month is required")
	}
	if !stockMonthlyBrokerRecommendationMonthPattern.MatchString(p.Month) {
		return fmt.Errorf("broker_recommend: invalid month %q, expected YYYYMM", p.Month)
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockMonthlyBrokerRecommendationFields, field) {
			return fmt.Errorf("broker_recommend: unknown field %q", field)
		}
	}

	return nil
}

// StockMonthlyBrokerRecommendationItem is one row of the broker_recommend response.
type StockMonthlyBrokerRecommendationItem struct {
	Month  string `json:"month"`
	Broker string `json:"broker"`
	TSCode string `json:"ts_code"`
	Name   string `json:"name"`
}

// StockMonthlyBrokerRecommendationList is a list of broker_recommend rows.
type StockMonthlyBrokerRecommendationList []*StockMonthlyBrokerRecommendationItem

// MonthlyBrokerRecommendation returns the stocks the brokers recommend every
// month, the data of a month is updated between the 1st and the 3rd day of
// the month.
//
// API: broker_recommend, see https://tushare.pro/document/2?doc_id=267.
// The API requires 6000 points and returns at most 1000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) MonthlyBrokerRecommendation(ctx context.Context, params *StockMonthlyBrokerRecommendationParams, opts ...*RequestOption) (StockMonthlyBrokerRecommendationList, error) {
	if params == nil {
		params = &StockMonthlyBrokerRecommendationParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockMonthlyBrokerRecommendationAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockMonthlyBrokerRecommendationList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
