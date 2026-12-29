package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the index_weight response.
const (
	IndexMonthlyWeightFieldIndexCode = "index_code"
	IndexMonthlyWeightFieldConCode   = "con_code"
	IndexMonthlyWeightFieldTradeDate = "trade_date"
	IndexMonthlyWeightFieldWeight    = "weight"
)

// Values accepted by the index_weight API.
var indexMonthlyWeightFields = []string{
	IndexMonthlyWeightFieldIndexCode,
	IndexMonthlyWeightFieldConCode,
	IndexMonthlyWeightFieldTradeDate,
	IndexMonthlyWeightFieldWeight,
}

// indexMonthlyWeightAPIName is the name of the index_weight API, it also keys the
// rate limit declared by the API in apiRateLimits.
const indexMonthlyWeightAPIName = "index_weight"

// IndexMonthlyWeightParams holds the input parameters of the index_weight API.
// IndexCode is required.
type IndexMonthlyWeightParams struct {
	// IndexCode is the TS index code, the API does not document its format, so it is sent as is.
	IndexCode string `json:"index_code,omitempty"`
	// TradeDate is the last trading day of the month, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *IndexMonthlyWeightParams) validate() error {
	if p.IndexCode == "" {
		return fmt.Errorf("index_weight: index_code is required")
	}
	if err := validateDate(indexMonthlyWeightAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(indexMonthlyWeightAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(indexMonthlyWeightAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(indexMonthlyWeightFields, field) {
			return fmt.Errorf("index_weight: unknown field %q", field)
		}
	}

	return nil
}

// IndexMonthlyWeightItem is one row of the index_weight response.
type IndexMonthlyWeightItem struct {
	IndexCode string  `json:"index_code"`
	ConCode   string  `json:"con_code"`
	TradeDate string  `json:"trade_date"`
	Weight    float64 `json:"weight"`
}

// IndexMonthlyWeightList is a list of index_weight rows.
type IndexMonthlyWeightList []*IndexMonthlyWeightItem

// MonthlyWeight returns the constituents of the indexes and their weights,
// the data is monthly and the trade date is the last trading day of the
// month.
//
// API: index_weight, see https://tushare.pro/document/2?doc_id=96.
// The API requires 2000 points. It documents no limit and offset, so the
// request is not paginated, and no frequency limit, so it falls back to the
// base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *IndexAPI) MonthlyWeight(ctx context.Context, params *IndexMonthlyWeightParams, opts ...*RequestOption) (IndexMonthlyWeightList, error) {
	if params == nil {
		params = &IndexMonthlyWeightParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: indexMonthlyWeightAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(IndexMonthlyWeightList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
