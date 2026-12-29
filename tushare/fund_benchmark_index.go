package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the mkt_idx_bmk response.
const (
	FundBenchmarkIndexFieldTSCode   = "ts_code"
	FundBenchmarkIndexFieldSymbol   = "symbol"
	FundBenchmarkIndexFieldName     = "name"
	FundBenchmarkIndexFieldFullname = "fullname"
	FundBenchmarkIndexFieldBmkLevel = "bmk_level"
	FundBenchmarkIndexFieldBmkType  = "bmk_type"
	FundBenchmarkIndexFieldBmkSrc   = "bmk_src"
	FundBenchmarkIndexFieldIdxType  = "idx_type"
)

// Values accepted by the mkt_idx_bmk API.
var fundBenchmarkIndexFields = []string{
	FundBenchmarkIndexFieldTSCode,
	FundBenchmarkIndexFieldSymbol,
	FundBenchmarkIndexFieldName,
	FundBenchmarkIndexFieldFullname,
	FundBenchmarkIndexFieldBmkLevel,
	FundBenchmarkIndexFieldBmkType,
	FundBenchmarkIndexFieldBmkSrc,
	FundBenchmarkIndexFieldIdxType,
}

// fundBenchmarkIndexAPIName is the name of the mkt_idx_bmk API, it also keys the
// rate limit declared by the API in apiRateLimits.
const fundBenchmarkIndexAPIName = "mkt_idx_bmk"

// FundBenchmarkIndexBmkLevel is the library a benchmark belongs to.
type FundBenchmarkIndexBmkLevel string

// Values accepted by FundBenchmarkIndexBmkLevel.
const (
	FundBenchmarkIndexBmkLevelFirst  FundBenchmarkIndexBmkLevel = "一类库"
	FundBenchmarkIndexBmkLevelSecond FundBenchmarkIndexBmkLevel = "二类库"
)

// fundBenchmarkIndexBmkLevels are the libraries accepted by the mkt_idx_bmk API.
var fundBenchmarkIndexBmkLevels = []FundBenchmarkIndexBmkLevel{
	FundBenchmarkIndexBmkLevelFirst,
	FundBenchmarkIndexBmkLevelSecond,
}

// FundBenchmarkIndexParams holds the input parameters of the mkt_idx_bmk API.
// Every parameter is optional.
type FundBenchmarkIndexParams struct {
	// TSCode is the TS index code, the API does not document its format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// BmkType selects the type of the benchmarks, the API documents 策略指数, 行业主题指数
	// and 宽基指数 as input while its example passes 宽基, so the value is sent as is.
	BmkType string `json:"bmk_type,omitempty"`
	// BmkLevel selects the library of the benchmarks.
	BmkLevel FundBenchmarkIndexBmkLevel `json:"bmk_level,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FundBenchmarkIndexParams) validate() error {
	if p.BmkLevel != "" && !slices.Contains(fundBenchmarkIndexBmkLevels, p.BmkLevel) {
		return fmt.Errorf("mkt_idx_bmk: invalid bmk_level %q", p.BmkLevel)
	}
	for _, field := range p.Fields {
		if !slices.Contains(fundBenchmarkIndexFields, field) {
			return fmt.Errorf("mkt_idx_bmk: unknown field %q", field)
		}
	}

	return nil
}

// FundBenchmarkIndexItem is one row of the mkt_idx_bmk response.
type FundBenchmarkIndexItem struct {
	TSCode   string `json:"ts_code"`
	Symbol   string `json:"symbol"`
	Name     string `json:"name"`
	Fullname string `json:"fullname"`
	BmkLevel string `json:"bmk_level"`
	BmkType  string `json:"bmk_type"`
	BmkSrc   string `json:"bmk_src"`
	IdxType  string `json:"idx_type"`
}

// FundBenchmarkIndexList is a list of mkt_idx_bmk rows.
type FundBenchmarkIndexList []*FundBenchmarkIndexItem

// BenchmarkIndex returns the performance benchmarks of the ETFs published by
// the index providers, the benchmarks are split into a first and a second
// level library.
//
// API: mkt_idx_bmk, see https://tushare.pro/document/2?doc_id=462.
// The API requires 5000 points and returns at most 500 rows per request, the
// whole list fits in a single request. It documents no limit and offset, so
// the request is not paginated, and no frequency limit, so it falls back to
// the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) BenchmarkIndex(ctx context.Context, params *FundBenchmarkIndexParams, opts ...*RequestOption) (FundBenchmarkIndexList, error) {
	if params == nil {
		params = &FundBenchmarkIndexParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: fundBenchmarkIndexAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundBenchmarkIndexList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
