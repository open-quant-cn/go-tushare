package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fx_obasic response.
const (
	FXBasicFieldTSCode          = "ts_code"
	FXBasicFieldName            = "name"
	FXBasicFieldClassify        = "classify"
	FXBasicFieldExchange        = "exchange"
	FXBasicFieldMinUnit         = "min_unit"
	FXBasicFieldMaxUnit         = "max_unit"
	FXBasicFieldPip             = "pip"
	FXBasicFieldPipCost         = "pip_cost"
	FXBasicFieldTragetSpread    = "traget_spread"
	FXBasicFieldMinStopDistance = "min_stop_distance"
	FXBasicFieldTradingHours    = "trading_hours"
	FXBasicFieldBreakTime       = "break_time"
)

// Values accepted by the fx_obasic API.
var fxBasicFields = []string{
	FXBasicFieldTSCode,
	FXBasicFieldName,
	FXBasicFieldClassify,
	FXBasicFieldExchange,
	FXBasicFieldMinUnit,
	FXBasicFieldMaxUnit,
	FXBasicFieldPip,
	FXBasicFieldPipCost,
	FXBasicFieldTragetSpread,
	FXBasicFieldMinStopDistance,
	FXBasicFieldTradingHours,
	FXBasicFieldBreakTime,
}

// fxBasicAPIName is the name of the fx_obasic API, it also keys the
// rate limit declared by the API in apiRateLimits.
const fxBasicAPIName = "fx_obasic"

// FXBasicClassify is the class of the foreign exchange instruments.
type FXBasicClassify string

// Values accepted by FXBasicClassify.
const (
	FXBasicClassifyFX        FXBasicClassify = "FX"
	FXBasicClassifyIndex     FXBasicClassify = "INDEX"
	FXBasicClassifyCommodity FXBasicClassify = "COMMODITY"
	FXBasicClassifyMetal     FXBasicClassify = "METAL"
	FXBasicClassifyBund      FXBasicClassify = "BUND"
	FXBasicClassifyCrypto    FXBasicClassify = "CRYPTO"
	FXBasicClassifyFXBasket  FXBasicClassify = "FX_BASKET"
)

// fxBasicClassifies are the classes accepted by the fx_obasic API.
var fxBasicClassifies = []FXBasicClassify{
	FXBasicClassifyFX,
	FXBasicClassifyIndex,
	FXBasicClassifyCommodity,
	FXBasicClassifyMetal,
	FXBasicClassifyBund,
	FXBasicClassifyCrypto,
	FXBasicClassifyFXBasket,
}

// FXBasicParams holds the input parameters of the fx_obasic API.
// Every parameter is optional.
type FXBasicParams struct {
	// Exchange is the broker of the data, only FXCM is documented.
	Exchange string `json:"exchange,omitempty"`
	// Classify selects the class of the instruments.
	Classify FXBasicClassify `json:"classify,omitempty"`
	// TSCode is the TS code of the instrument, for example AUS200.FXCM.
	TSCode string `json:"ts_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FXBasicParams) validate() error {
	if p.Classify != "" && !slices.Contains(fxBasicClassifies, p.Classify) {
		return fmt.Errorf("fx_obasic: invalid classify %q", p.Classify)
	}
	for _, field := range p.Fields {
		if !slices.Contains(fxBasicFields, field) {
			return fmt.Errorf("fx_obasic: unknown field %q", field)
		}
	}

	return nil
}

// FXBasicItem is one row of the fx_obasic response.
type FXBasicItem struct {
	TSCode          string  `json:"ts_code"`
	Name            string  `json:"name"`
	Classify        string  `json:"classify"`
	Exchange        string  `json:"exchange"`
	MinUnit         float64 `json:"min_unit"`
	MaxUnit         float64 `json:"max_unit"`
	Pip             float64 `json:"pip"`
	PipCost         float64 `json:"pip_cost"`
	TragetSpread    float64 `json:"traget_spread"`
	MinStopDistance float64 `json:"min_stop_distance"`
	TradingHours    string  `json:"trading_hours"`
	BreakTime       string  `json:"break_time"`
}

// FXBasicList is a list of fx_obasic rows.
type FXBasicList []*FXBasicItem

// FXBasic returns the basic information of the foreign exchange instruments
// traded overseas, only the data of the FXCM broker is available.
//
// API: fx_obasic, see https://tushare.pro/document/2?doc_id=178.
// The API requires 2000 points and returns all the data in one request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *ForexAPI) FXBasic(ctx context.Context, params *FXBasicParams, opts ...*RequestOption) (FXBasicList, error) {
	if params == nil {
		params = &FXBasicParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: fxBasicAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FXBasicList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
