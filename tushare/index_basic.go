package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the index_basic response.
const (
	IndexBasicFieldTSCode     = "ts_code"
	IndexBasicFieldName       = "name"
	IndexBasicFieldFullname   = "fullname"
	IndexBasicFieldMarket     = "market"
	IndexBasicFieldPublisher  = "publisher"
	IndexBasicFieldIndexType  = "index_type"
	IndexBasicFieldCategory   = "category"
	IndexBasicFieldBaseDate   = "base_date"
	IndexBasicFieldBasePoint  = "base_point"
	IndexBasicFieldListDate   = "list_date"
	IndexBasicFieldWeightRule = "weight_rule"
	IndexBasicFieldDesc       = "desc"
	IndexBasicFieldExpDate    = "exp_date"
)

// Values accepted by the index_basic API.
var IndexBasicFields = []string{
	IndexBasicFieldTSCode,
	IndexBasicFieldName,
	IndexBasicFieldFullname,
	IndexBasicFieldMarket,
	IndexBasicFieldPublisher,
	IndexBasicFieldIndexType,
	IndexBasicFieldCategory,
	IndexBasicFieldBaseDate,
	IndexBasicFieldBasePoint,
	IndexBasicFieldListDate,
	IndexBasicFieldWeightRule,
	IndexBasicFieldDesc,
	IndexBasicFieldExpDate,
}

// IndexBasicAPIName is the name of the index_basic API, it also keys the
// rate limit declared by the API in apiRateLimits.
const IndexBasicAPIName = "index_basic"

// IndexBasicMarket is the market or the provider of an index.
type IndexBasicMarket string

// Values accepted by IndexBasicMarket.
const (
	IndexBasicMarketCSI  IndexBasicMarket = "CSI"
	IndexBasicMarketSSE  IndexBasicMarket = "SSE"
	IndexBasicMarketSZSE IndexBasicMarket = "SZSE"
	IndexBasicMarketSW   IndexBasicMarket = "SW"
)

// IndexBasicMarkets are the markets accepted by the index_basic API.
var IndexBasicMarkets = []IndexBasicMarket{
	IndexBasicMarketCSI,
	IndexBasicMarketSSE,
	IndexBasicMarketSZSE,
	IndexBasicMarketSW,
}

// IndexBasicParams holds the input parameters of the index_basic API.
// Every parameter is optional.
type IndexBasicParams struct {
	// TSCode is the TS index code, the API does not document its format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// Symbol is the index code without its suffix, several codes separated by commas are accepted.
	Symbol string `json:"symbol,omitempty"`
	// Name is the short name of the index.
	Name string `json:"name,omitempty"`
	// Market selects the market or the provider of the indexes, it defaults to SSE.
	Market IndexBasicMarket `json:"market,omitempty"`
	// Publisher is the publisher of the index.
	Publisher string `json:"publisher,omitempty"`
	// Category is the category of the index, for example the scale indexes.
	Category string `json:"category,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *IndexBasicParams) validate() error {
	if p.Market != "" && !slices.Contains(IndexBasicMarkets, p.Market) {
		return fmt.Errorf("index_basic: invalid market %q", p.Market)
	}
	for _, field := range p.Fields {
		if !slices.Contains(IndexBasicFields, field) {
			return fmt.Errorf("index_basic: unknown field %q", field)
		}
	}

	return nil
}

// IndexBasicItem is one row of the index_basic response.
type IndexBasicItem struct {
	TSCode     string  `json:"ts_code"`
	Name       string  `json:"name"`
	Fullname   string  `json:"fullname"`
	Market     string  `json:"market"`
	Publisher  string  `json:"publisher"`
	IndexType  string  `json:"index_type"`
	Category   string  `json:"category"`
	BaseDate   string  `json:"base_date"`
	BasePoint  float64 `json:"base_point"`
	ListDate   string  `json:"list_date"`
	WeightRule string  `json:"weight_rule"`
	Desc       string  `json:"desc"`
	ExpDate    string  `json:"exp_date"`
}

// IndexBasicList is a list of index_basic rows.
type IndexBasicList []*IndexBasicItem

// Basic returns the basic information of the indexes, the data starts on
// 1990-01-01 and is updated at 18:00 every day.
//
// API: index_basic, see https://tushare.pro/document/2?doc_id=94.
// The API requires 2000 points and returns at most 8000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *IndexAPI) Basic(ctx context.Context, params *IndexBasicParams, opts ...*RequestOption) (IndexBasicList, error) {
	if params == nil {
		params = &IndexBasicParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: IndexBasicAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(IndexBasicList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
