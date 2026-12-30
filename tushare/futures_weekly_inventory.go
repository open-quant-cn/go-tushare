package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fut_inv_weekly response.
const (
	FuturesWeeklyInventoryFieldTSCode      = "ts_code"
	FuturesWeeklyInventoryFieldTradeDate   = "trade_date"
	FuturesWeeklyInventoryFieldFutName     = "fut_name"
	FuturesWeeklyInventoryFieldExchange    = "exchange"
	FuturesWeeklyInventoryFieldArea        = "area"
	FuturesWeeklyInventoryFieldWarehouse   = "warehouse"
	FuturesWeeklyInventoryFieldGrade       = "grade"
	FuturesWeeklyInventoryFieldPreTotal    = "pre_total"
	FuturesWeeklyInventoryFieldPreFutures  = "pre_futures"
	FuturesWeeklyInventoryFieldCurTotal    = "cur_total"
	FuturesWeeklyInventoryFieldCurFutures  = "cur_futures"
	FuturesWeeklyInventoryFieldChgTotal    = "chg_total"
	FuturesWeeklyInventoryFieldChgFutures  = "chg_futures"
	FuturesWeeklyInventoryFieldPreCapacity = "pre_capacity"
	FuturesWeeklyInventoryFieldCurCapacity = "cur_capacity"
	FuturesWeeklyInventoryFieldChgCapacity = "chg_capacity"
	FuturesWeeklyInventoryFieldUnit        = "unit"
)

// Values accepted by the fut_inv_weekly API.
var (
	FuturesWeeklyInventoryFields = []string{
		FuturesWeeklyInventoryFieldTSCode,
		FuturesWeeklyInventoryFieldTradeDate,
		FuturesWeeklyInventoryFieldFutName,
		FuturesWeeklyInventoryFieldExchange,
		FuturesWeeklyInventoryFieldArea,
		FuturesWeeklyInventoryFieldWarehouse,
		FuturesWeeklyInventoryFieldGrade,
		FuturesWeeklyInventoryFieldPreTotal,
		FuturesWeeklyInventoryFieldPreFutures,
		FuturesWeeklyInventoryFieldCurTotal,
		FuturesWeeklyInventoryFieldCurFutures,
		FuturesWeeklyInventoryFieldChgTotal,
		FuturesWeeklyInventoryFieldChgFutures,
		FuturesWeeklyInventoryFieldPreCapacity,
		FuturesWeeklyInventoryFieldCurCapacity,
		FuturesWeeklyInventoryFieldChgCapacity,
		FuturesWeeklyInventoryFieldUnit,
	}
)

// FuturesWeeklyInventoryAPIName is the name of the fut_inv_weekly API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FuturesWeeklyInventoryAPIName = "fut_inv_weekly"

// FuturesWeeklyInventoryParams holds the input parameters of the
// fut_inv_weekly API. Every parameter is optional.
type FuturesWeeklyInventoryParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// TSCode is the code of the futures product, for example ZN.
	TSCode string `json:"ts_code,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FuturesWeeklyInventoryParams) validate() error {
	if err := validateDate(FuturesWeeklyInventoryAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(FuturesWeeklyInventoryAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(FuturesWeeklyInventoryAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(FuturesWeeklyInventoryFields, field) {
			return fmt.Errorf("fut_inv_weekly: unknown field %q", field)
		}
	}

	return nil
}

// FuturesWeeklyInventoryItem is one row of the fut_inv_weekly response.
type FuturesWeeklyInventoryItem struct {
	TSCode      string   `json:"ts_code"`
	TradeDate   string   `json:"trade_date"`
	FutName     string   `json:"fut_name"`
	Exchange    Exchange `json:"exchange"`
	Area        string   `json:"area"`
	Warehouse   string   `json:"warehouse"`
	Grade       string   `json:"grade"`
	PreTotal    float64  `json:"pre_total"`
	PreFutures  float64  `json:"pre_futures"`
	CurTotal    float64  `json:"cur_total"`
	CurFutures  float64  `json:"cur_futures"`
	ChgTotal    float64  `json:"chg_total"`
	ChgFutures  float64  `json:"chg_futures"`
	PreCapacity float64  `json:"pre_capacity"`
	CurCapacity float64  `json:"cur_capacity"`
	ChgCapacity float64  `json:"chg_capacity"`
	Unit        string   `json:"unit"`
}

// FuturesWeeklyInventoryList is a list of fut_inv_weekly rows.
type FuturesWeeklyInventoryList []*FuturesWeeklyInventoryItem

// FuturesWeeklyInventory returns the weekly inventory report of the Shanghai
// Futures Exchange, the other exchanges do not publish it.
//
// API: fut_inv_weekly, see https://tushare.pro/document/2?doc_id=495.
// The API requires 5000 points and returns at most 3000 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FuturesAPI) FuturesWeeklyInventory(ctx context.Context, params *FuturesWeeklyInventoryParams, opts ...*RequestOption) (FuturesWeeklyInventoryList, error) {
	if params == nil {
		params = &FuturesWeeklyInventoryParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FuturesWeeklyInventoryAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FuturesWeeklyInventoryList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
