package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the sge_basic response.
const (
	SpotBasicSGEFieldTSCode     = "ts_code"
	SpotBasicSGEFieldTSName     = "ts_name"
	SpotBasicSGEFieldTradeType  = "trade_type"
	SpotBasicSGEFieldTUnit      = "t_unit"
	SpotBasicSGEFieldPUnit      = "p_unit"
	SpotBasicSGEFieldMinChange  = "min_change"
	SpotBasicSGEFieldPriceLimit = "price_limit"
	SpotBasicSGEFieldMinVol     = "min_vol"
	SpotBasicSGEFieldMaxVol     = "max_vol"
	SpotBasicSGEFieldTradeMode  = "trade_mode"
	SpotBasicSGEFieldMarginRate = "margin_rate"
	SpotBasicSGEFieldLiqRate    = "liq_rate"
	SpotBasicSGEFieldTradeTime  = "trade_time"
	SpotBasicSGEFieldListDate   = "list_date"
)

// Values accepted by the sge_basic API.
var (
	SpotBasicSGEFields = []string{
		SpotBasicSGEFieldTSCode,
		SpotBasicSGEFieldTSName,
		SpotBasicSGEFieldTradeType,
		SpotBasicSGEFieldTUnit,
		SpotBasicSGEFieldPUnit,
		SpotBasicSGEFieldMinChange,
		SpotBasicSGEFieldPriceLimit,
		SpotBasicSGEFieldMinVol,
		SpotBasicSGEFieldMaxVol,
		SpotBasicSGEFieldTradeMode,
		SpotBasicSGEFieldMarginRate,
		SpotBasicSGEFieldLiqRate,
		SpotBasicSGEFieldTradeTime,
		SpotBasicSGEFieldListDate,
	}
)

// SpotBasicSGEAPIName is the name of the sge_basic API, it also keys the
// rate limit declared by the API in apiRateLimits.
const SpotBasicSGEAPIName = "sge_basic"

// SpotBasicSGEParams holds the input parameters of the sge_basic API. Every
// parameter is optional.
type SpotBasicSGEParams struct {
	// TSCode is the code of the spot contract, several codes are separated by
	// commas, every contract is returned when it is empty.
	TSCode string `json:"ts_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *SpotBasicSGEParams) validate() error {
	for _, field := range p.Fields {
		if !slices.Contains(SpotBasicSGEFields, field) {
			return fmt.Errorf("sge_basic: unknown field %q", field)
		}
	}

	return nil
}

// SpotBasicSGEItem is one row of the sge_basic response.
type SpotBasicSGEItem struct {
	TSCode     string  `json:"ts_code"`
	TSName     string  `json:"ts_name"`
	TradeType  string  `json:"trade_type"`
	TUnit      float64 `json:"t_unit"`
	PUnit      float64 `json:"p_unit"`
	MinChange  float64 `json:"min_change"`
	PriceLimit float64 `json:"price_limit"`
	MinVol     int     `json:"min_vol"`
	MaxVol     int     `json:"max_vol"`
	TradeMode  string  `json:"trade_mode"`
	MarginRate float64 `json:"margin_rate"`
	LiqRate    float64 `json:"liq_rate"`
	TradeTime  string  `json:"trade_time"`
	ListDate   string  `json:"list_date"`
}

// SpotBasicSGEList is a list of sge_basic rows.
type SpotBasicSGEList []*SpotBasicSGEItem

// SpotBasicSGE returns the basic information of the spot contracts of the
// Shanghai Gold Exchange.
//
// API: sge_basic, see https://tushare.pro/document/2?doc_id=284.
// The API requires 5000 points and returns at most 100 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *SpotAPI) SpotBasicSGE(ctx context.Context, params *SpotBasicSGEParams, opts ...*RequestOption) (SpotBasicSGEList, error) {
	if params == nil {
		params = &SpotBasicSGEParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: SpotBasicSGEAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(SpotBasicSGEList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
