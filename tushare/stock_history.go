package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the bak_basic response.
const (
	StockHistoryFieldTradeDate        = "trade_date"
	StockHistoryFieldTSCode           = "ts_code"
	StockHistoryFieldName             = "name"
	StockHistoryFieldIndustry         = "industry"
	StockHistoryFieldArea             = "area"
	StockHistoryFieldPE               = "pe"
	StockHistoryFieldFloatShare       = "float_share"
	StockHistoryFieldTotalShare       = "total_share"
	StockHistoryFieldTotalAssets      = "total_assets"
	StockHistoryFieldLiquidAssets     = "liquid_assets"
	StockHistoryFieldFixedAssets      = "fixed_assets"
	StockHistoryFieldReserved         = "reserved"
	StockHistoryFieldReservedPershare = "reserved_pershare"
	StockHistoryFieldEPS              = "eps"
	StockHistoryFieldBVPS             = "bvps"
	StockHistoryFieldPB               = "pb"
	StockHistoryFieldListDate         = "list_date"
	StockHistoryFieldUndp             = "undp"
	StockHistoryFieldPerUndp          = "per_undp"
	StockHistoryFieldRevYoy           = "rev_yoy"
	StockHistoryFieldProfitYoy        = "profit_yoy"
	StockHistoryFieldGPR              = "gpr"
	StockHistoryFieldNPR              = "npr"
	StockHistoryFieldHolderNum        = "holder_num"
)

// Values accepted by the bak_basic API.
var StockHistoryFields = []string{
	StockHistoryFieldTradeDate,
	StockHistoryFieldTSCode,
	StockHistoryFieldName,
	StockHistoryFieldIndustry,
	StockHistoryFieldArea,
	StockHistoryFieldPE,
	StockHistoryFieldFloatShare,
	StockHistoryFieldTotalShare,
	StockHistoryFieldTotalAssets,
	StockHistoryFieldLiquidAssets,
	StockHistoryFieldFixedAssets,
	StockHistoryFieldReserved,
	StockHistoryFieldReservedPershare,
	StockHistoryFieldEPS,
	StockHistoryFieldBVPS,
	StockHistoryFieldPB,
	StockHistoryFieldListDate,
	StockHistoryFieldUndp,
	StockHistoryFieldPerUndp,
	StockHistoryFieldRevYoy,
	StockHistoryFieldProfitYoy,
	StockHistoryFieldGPR,
	StockHistoryFieldNPR,
	StockHistoryFieldHolderNum,
}

// StockHistoryAPIName is the name of the bak_basic API, it also keys the rate
// limit declared by the API in apiRateLimits.
const StockHistoryAPIName = "bak_basic"

// stockHistoryPageSize is the number of rows of a page, the API returns at
// most 7000 rows per call.
const stockHistoryPageSize = 7000

// stockHistoryMinDate is the first date the API has data for, earlier history
// cannot be fetched.
const stockHistoryMinDate = "20160101"

// StockHistoryParams holds the input parameters of the bak_basic API.
type StockHistoryParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validateHistoryDate checks that the date parameter of the API is empty, a
// real date formatted as YYYYMMDD and not earlier than the first date the API
// has data for.
func validateHistoryDate(name, value string) error {
	if err := validateDate(StockHistoryAPIName, name, value); err != nil {
		return err
	}
	if value != "" && value < stockHistoryMinDate {
		return fmt.Errorf("bak_basic: %s %q is earlier than %s", name, value, stockHistoryMinDate)
	}

	return nil
}

// validate checks the parameters against the values accepted by the API.
func (p *StockHistoryParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("bak_basic: invalid ts_code %q", p.TSCode)
	}
	if err := validateHistoryDate("trade_date", p.TradeDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockHistoryFields, field) {
			return fmt.Errorf("bak_basic: unknown field %q", field)
		}
	}

	return nil
}

// StockHistoryItem is one row of the bak_basic response.
type StockHistoryItem struct {
	TradeDate        string  `json:"trade_date"`
	TSCode           string  `json:"ts_code"`
	Name             string  `json:"name"`
	Industry         string  `json:"industry"`
	Area             string  `json:"area"`
	PE               float64 `json:"pe"`
	FloatShare       float64 `json:"float_share"`
	TotalShare       float64 `json:"total_share"`
	TotalAssets      float64 `json:"total_assets"`
	LiquidAssets     float64 `json:"liquid_assets"`
	FixedAssets      float64 `json:"fixed_assets"`
	Reserved         float64 `json:"reserved"`
	ReservedPershare float64 `json:"reserved_pershare"`
	EPS              float64 `json:"eps"`
	BVPS             float64 `json:"bvps"`
	PB               float64 `json:"pb"`
	ListDate         string  `json:"list_date"`
	Undp             float64 `json:"undp"`
	PerUndp          float64 `json:"per_undp"`
	RevYoy           float64 `json:"rev_yoy"`
	ProfitYoy        float64 `json:"profit_yoy"`
	GPR              float64 `json:"gpr"`
	NPR              float64 `json:"npr"`
	HolderNum        int     `json:"holder_num"`
}

// StockHistoryList is a list of bak_basic rows.
type StockHistoryList []*StockHistoryItem

// stockHistoryRequestParams are the params of a bak_basic page.
type stockHistoryRequestParams struct {
	*StockHistoryParams
	page
}

// History returns the stock list of every trading day of the history, with the
// valuation and the share capital of every stock. The parameters select the
// trading days to fetch.
//
// API: bak_basic, see https://tushare.pro/document/2?doc_id=262.
// The API requires 5000 points, returns at most 7000 rows per call and has no
// data before 2016, so the request is paginated with 7000 rows per page.
// It documents no frequency limit, every page falls back to the base rate
// limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) History(ctx context.Context, params *StockHistoryParams, opts ...*RequestOption) (StockHistoryList, error) {
	if params == nil {
		params = &StockHistoryParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName:  StockHistoryAPIName,
		Params:   &stockHistoryRequestParams{StockHistoryParams: params},
		Fields:   strings.Join(params.Fields, ","),
		Paginate: true,
		PageSize: stockHistoryPageSize,
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockHistoryList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
