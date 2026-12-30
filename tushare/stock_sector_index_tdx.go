package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the tdx_index response.
const (
	StockSectorIndexTDXFieldTSCode     = "ts_code"
	StockSectorIndexTDXFieldTradeDate  = "trade_date"
	StockSectorIndexTDXFieldName       = "name"
	StockSectorIndexTDXFieldIdxType    = "idx_type"
	StockSectorIndexTDXFieldIdxCount   = "idx_count"
	StockSectorIndexTDXFieldTotalShare = "total_share"
	StockSectorIndexTDXFieldFloatShare = "float_share"
	StockSectorIndexTDXFieldTotalMV    = "total_mv"
	StockSectorIndexTDXFieldFloatMV    = "float_mv"
)

// Values accepted by the tdx_index API.
var StockSectorIndexTDXFields = []string{
	StockSectorIndexTDXFieldTSCode,
	StockSectorIndexTDXFieldTradeDate,
	StockSectorIndexTDXFieldName,
	StockSectorIndexTDXFieldIdxType,
	StockSectorIndexTDXFieldIdxCount,
	StockSectorIndexTDXFieldTotalShare,
	StockSectorIndexTDXFieldFloatShare,
	StockSectorIndexTDXFieldTotalMV,
	StockSectorIndexTDXFieldFloatMV,
}

// StockSectorIndexTDXAPIName is the name of the tdx_index API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockSectorIndexTDXAPIName = "tdx_index"

// StockSectorIndexTDXIdxType is the type of the board of the tdx_index API.
type StockSectorIndexTDXIdxType string

// Values accepted by StockSectorIndexTDXIdxType.
const (
	StockSectorIndexTDXIdxTypeConcept  StockSectorIndexTDXIdxType = "概念板块"
	StockSectorIndexTDXIdxTypeIndustry StockSectorIndexTDXIdxType = "行业板块"
	StockSectorIndexTDXIdxTypeStyle    StockSectorIndexTDXIdxType = "风格板块"
	StockSectorIndexTDXIdxTypeRegion   StockSectorIndexTDXIdxType = "地区板块"
)

// StockSectorIndexTDXIdxTypes are the board types accepted by the tdx_index API.
var StockSectorIndexTDXIdxTypes = []StockSectorIndexTDXIdxType{
	StockSectorIndexTDXIdxTypeConcept,
	StockSectorIndexTDXIdxTypeIndustry,
	StockSectorIndexTDXIdxTypeStyle,
	StockSectorIndexTDXIdxTypeRegion,
}

// StockSectorIndexTDXParams holds the input parameters of the tdx_index API.
// Every parameter is optional.
type StockSectorIndexTDXParams struct {
	// TSCode is the code of the board, the API documents the xxxxxx.TDX format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// IdxType selects the type of the board.
	IdxType StockSectorIndexTDXIdxType `json:"idx_type,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockSectorIndexTDXParams) validate() error {
	if err := validateDate(StockSectorIndexTDXAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if p.IdxType != "" && !slices.Contains(StockSectorIndexTDXIdxTypes, p.IdxType) {
		return fmt.Errorf("tdx_index: invalid idx_type %q", p.IdxType)
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockSectorIndexTDXFields, field) {
			return fmt.Errorf("tdx_index: unknown field %q", field)
		}
	}

	return nil
}

// StockSectorIndexTDXItem is one row of the tdx_index response.
type StockSectorIndexTDXItem struct {
	TSCode     string  `json:"ts_code"`
	TradeDate  string  `json:"trade_date"`
	Name       string  `json:"name"`
	IdxType    string  `json:"idx_type"`
	IdxCount   int     `json:"idx_count"`
	TotalShare float64 `json:"total_share"`
	FloatShare float64 `json:"float_share"`
	TotalMV    float64 `json:"total_mv"`
	FloatMV    float64 `json:"float_mv"`
}

// StockSectorIndexTDXList is a list of tdx_index rows.
type StockSectorIndexTDXList []*StockSectorIndexTDXItem

// SectorIndexTDX returns the boards of Tongdaxin, including the concept, the
// industry, the style and the region boards.
//
// API: tdx_index, see https://tushare.pro/document/2?doc_id=376.
// The API requires 6000 points and returns at most 1000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) SectorIndexTDX(ctx context.Context, params *StockSectorIndexTDXParams, opts ...*RequestOption) (StockSectorIndexTDXList, error) {
	if params == nil {
		params = &StockSectorIndexTDXParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockSectorIndexTDXAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockSectorIndexTDXList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
