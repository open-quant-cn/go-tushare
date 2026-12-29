package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the ci_index_weight_d response.
const (
	IndexDailyWeightCIFieldTSCode    = "ts_code"
	IndexDailyWeightCIFieldConCode   = "con_code"
	IndexDailyWeightCIFieldTradeDate = "trade_date"
	IndexDailyWeightCIFieldIndexType = "index_type"
	IndexDailyWeightCIFieldWeight    = "weight"
)

// Values accepted by the ci_index_weight_d API.
var indexDailyWeightCIFields = []string{
	IndexDailyWeightCIFieldTSCode,
	IndexDailyWeightCIFieldConCode,
	IndexDailyWeightCIFieldTradeDate,
	IndexDailyWeightCIFieldIndexType,
	IndexDailyWeightCIFieldWeight,
}

// indexDailyWeightCIAPIName is the name of the ci_index_weight_d API, it also keys the
// rate limit declared by the API in apiRateLimits.
const indexDailyWeightCIAPIName = "ci_index_weight_d"

// IndexDailyWeightCIIndexType is the level of the industry index of CITIC.
type IndexDailyWeightCIIndexType string

// Values accepted by IndexDailyWeightCIIndexType.
const (
	IndexDailyWeightCIIndexTypeL1 IndexDailyWeightCIIndexType = "l1"
	IndexDailyWeightCIIndexTypeL2 IndexDailyWeightCIIndexType = "l2"
	IndexDailyWeightCIIndexTypeL3 IndexDailyWeightCIIndexType = "l3"
)

// indexDailyWeightCIIndexTypes are the levels accepted by the ci_index_weight_d API.
var indexDailyWeightCIIndexTypes = []IndexDailyWeightCIIndexType{
	IndexDailyWeightCIIndexTypeL1,
	IndexDailyWeightCIIndexTypeL2,
	IndexDailyWeightCIIndexTypeL3,
}

// IndexDailyWeightCIParams holds the input parameters of the ci_index_weight_d API.
// TSCode or TradeDate is required.
type IndexDailyWeightCIParams struct {
	// TSCode is the code of the industry index of CITIC, the API does not document its format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// ConCode is the TS stock code of a constituent, a single code or several codes separated by commas.
	ConCode string `json:"con_code,omitempty"`
	// IndexType selects the level of the industry indexes.
	IndexType IndexDailyWeightCIIndexType `json:"index_type,omitempty"`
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
func (p *IndexDailyWeightCIParams) validate() error {
	if p.TSCode == "" && p.TradeDate == "" {
		return fmt.Errorf("ci_index_weight_d: ts_code or trade_date is required")
	}
	if p.ConCode != "" && !tsCodePattern.MatchString(p.ConCode) {
		return fmt.Errorf("ci_index_weight_d: invalid con_code %q", p.ConCode)
	}
	if p.IndexType != "" && !slices.Contains(indexDailyWeightCIIndexTypes, p.IndexType) {
		return fmt.Errorf("ci_index_weight_d: invalid index_type %q", p.IndexType)
	}
	if err := validateDate(indexDailyWeightCIAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(indexDailyWeightCIAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(indexDailyWeightCIAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(indexDailyWeightCIFields, field) {
			return fmt.Errorf("ci_index_weight_d: unknown field %q", field)
		}
	}

	return nil
}

// IndexDailyWeightCIItem is one row of the ci_index_weight_d response.
type IndexDailyWeightCIItem struct {
	TSCode    string  `json:"ts_code"`
	ConCode   string  `json:"con_code"`
	TradeDate string  `json:"trade_date"`
	IndexType string  `json:"index_type"`
	Weight    float64 `json:"weight"`
}

// IndexDailyWeightCIList is a list of ci_index_weight_d rows.
type IndexDailyWeightCIList []*IndexDailyWeightCIItem

// DailyWeightCI returns the daily constituents of the industry indexes of
// CITIC and their weights, the industries of a stock are extracted by its
// code.
//
// API: ci_index_weight_d, see https://tushare.pro/document/2?doc_id=518.
// The API requires 10000 points and returns at most 8000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *IndexAPI) DailyWeightCI(ctx context.Context, params *IndexDailyWeightCIParams, opts ...*RequestOption) (IndexDailyWeightCIList, error) {
	if params == nil {
		params = &IndexDailyWeightCIParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: indexDailyWeightCIAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(IndexDailyWeightCIList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
