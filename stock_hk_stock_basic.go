package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the hk_basic response.
const (
	HKStockBasicFieldTSCode     = "ts_code"
	HKStockBasicFieldName       = "name"
	HKStockBasicFieldFullname   = "fullname"
	HKStockBasicFieldEnname     = "enname"
	HKStockBasicFieldCnSpell    = "cn_spell"
	HKStockBasicFieldMarket     = "market"
	HKStockBasicFieldListStatus = "list_status"
	HKStockBasicFieldListDate   = "list_date"
	HKStockBasicFieldDelistDate = "delist_date"
	HKStockBasicFieldTradeUnit  = "trade_unit"
	HKStockBasicFieldIsin       = "isin"
	HKStockBasicFieldCurrType   = "curr_type"
)

// Values accepted by the hk_basic API.
var hkStockBasicFields = []string{
	HKStockBasicFieldTSCode,
	HKStockBasicFieldName,
	HKStockBasicFieldFullname,
	HKStockBasicFieldEnname,
	HKStockBasicFieldCnSpell,
	HKStockBasicFieldMarket,
	HKStockBasicFieldListStatus,
	HKStockBasicFieldListDate,
	HKStockBasicFieldDelistDate,
	HKStockBasicFieldTradeUnit,
	HKStockBasicFieldIsin,
	HKStockBasicFieldCurrType,
}

// hkStockBasicAPIName is the name of the hk_basic API, it also keys the
// rate limit declared by the API in apiRateLimits.
const hkStockBasicAPIName = "hk_basic"

// HKStockBasicListStatus is the listing status of a Hong Kong stock.
type HKStockBasicListStatus string

// Values accepted by HKStockBasicListStatus.
const (
	HKStockBasicListStatusListed   HKStockBasicListStatus = "L"
	HKStockBasicListStatusDelisted HKStockBasicListStatus = "D"
	HKStockBasicListStatusPending  HKStockBasicListStatus = "P"
)

// hkStockBasicListStatuses are the listing statuses accepted by the hk_basic API.
var hkStockBasicListStatuses = []HKStockBasicListStatus{
	HKStockBasicListStatusListed,
	HKStockBasicListStatusDelisted,
	HKStockBasicListStatusPending,
}

// HKStockBasicParams holds the input parameters of the hk_basic API.
// Every parameter is optional.
type HKStockBasicParams struct {
	// TSCode is the TS code of a Hong Kong stock, the API does not document its format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// ListStatus selects the listing status of the stocks, it defaults to HKStockBasicListStatusListed.
	ListStatus HKStockBasicListStatus `json:"list_status,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *HKStockBasicParams) validate() error {
	if p.ListStatus != "" && !slices.Contains(hkStockBasicListStatuses, p.ListStatus) {
		return fmt.Errorf("hk_basic: invalid list_status %q", p.ListStatus)
	}
	for _, field := range p.Fields {
		if !slices.Contains(hkStockBasicFields, field) {
			return fmt.Errorf("hk_basic: unknown field %q", field)
		}
	}

	return nil
}

// HKStockBasicItem is one row of the hk_basic response.
type HKStockBasicItem struct {
	TSCode     string  `json:"ts_code"`
	Name       string  `json:"name"`
	Fullname   string  `json:"fullname"`
	Enname     string  `json:"enname"`
	CnSpell    string  `json:"cn_spell"`
	Market     string  `json:"market"`
	ListStatus string  `json:"list_status"`
	ListDate   string  `json:"list_date"`
	DelistDate string  `json:"delist_date"`
	TradeUnit  float64 `json:"trade_unit"`
	Isin       string  `json:"isin"`
	CurrType   string  `json:"curr_type"`
}

// HKStockBasicList is a list of hk_basic rows.
type HKStockBasicList []*HKStockBasicItem

// HKStockBasic returns the basic information of the Hong Kong stocks, every
// stock of the selected listing status is returned.
//
// API: hk_basic, see https://tushare.pro/document/2?doc_id=191.
// The API requires 2000 points and returns every stock in a single request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) HKStockBasic(ctx context.Context, params *HKStockBasicParams, opts ...*RequestOption) (HKStockBasicList, error) {
	if params == nil {
		params = &HKStockBasicParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: hkStockBasicAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(HKStockBasicList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
