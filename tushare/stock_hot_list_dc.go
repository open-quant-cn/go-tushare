package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the dc_hot response.
const (
	StockHotListDCFieldTradeDate    = "trade_date"
	StockHotListDCFieldDataType     = "data_type"
	StockHotListDCFieldTSCode       = "ts_code"
	StockHotListDCFieldTSName       = "ts_name"
	StockHotListDCFieldRank         = "rank"
	StockHotListDCFieldPctChange    = "pct_change"
	StockHotListDCFieldCurrentPrice = "current_price"
	StockHotListDCFieldRankTime     = "rank_time"
)

// Values accepted by the dc_hot API.
var StockHotListDCFields = []string{
	StockHotListDCFieldTradeDate,
	StockHotListDCFieldDataType,
	StockHotListDCFieldTSCode,
	StockHotListDCFieldTSName,
	StockHotListDCFieldRank,
	StockHotListDCFieldPctChange,
	StockHotListDCFieldCurrentPrice,
	StockHotListDCFieldRankTime,
}

// StockHotListDCAPIName is the name of the dc_hot API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockHotListDCAPIName = "dc_hot"

// StockHotListDCMarket is the market of the hot list of the dc_hot API.
type StockHotListDCMarket string

// Values accepted by StockHotListDCMarket.
const (
	StockHotListDCMarketAShare StockHotListDCMarket = "A股市场"
	StockHotListDCMarketETF    StockHotListDCMarket = "ETF基金"
	StockHotListDCMarketHK     StockHotListDCMarket = "港股市场"
	StockHotListDCMarketUS     StockHotListDCMarket = "美股市场"
)

// StockHotListDCMarkets are the markets accepted by the dc_hot API.
var StockHotListDCMarkets = []StockHotListDCMarket{
	StockHotListDCMarketAShare,
	StockHotListDCMarketETF,
	StockHotListDCMarketHK,
	StockHotListDCMarketUS,
}

// StockHotListDCHotType is the type of the hot list of the dc_hot API.
type StockHotListDCHotType string

// Values accepted by StockHotListDCHotType.
const (
	StockHotListDCHotTypePopularity StockHotListDCHotType = "人气榜"
	StockHotListDCHotTypeSurge      StockHotListDCHotType = "飙升榜"
)

// StockHotListDCHotTypes are the hot list types accepted by the dc_hot API.
var StockHotListDCHotTypes = []StockHotListDCHotType{
	StockHotListDCHotTypePopularity,
	StockHotListDCHotTypeSurge,
}

// StockHotListDCIsNew reports whether the hot list is the latest one of the dc_hot API.
type StockHotListDCIsNew string

// Values accepted by StockHotListDCIsNew.
const (
	StockHotListDCIsNewYes StockHotListDCIsNew = "Y"
	StockHotListDCIsNewNo  StockHotListDCIsNew = "N"
)

// StockHotListDCIsNews are the values accepted by the is_new parameter of the dc_hot API.
var StockHotListDCIsNews = []StockHotListDCIsNew{
	StockHotListDCIsNewYes,
	StockHotListDCIsNewNo,
}

// StockHotListDCParams holds the input parameters of the dc_hot API.
// Every parameter is optional.
type StockHotListDCParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// TSCode is the code of the security, the API covers several markets, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// Market selects the market of the hot list.
	Market StockHotListDCMarket `json:"market,omitempty"`
	// HotType selects the type of the hot list.
	HotType StockHotListDCHotType `json:"hot_type,omitempty"`
	// IsNew selects the latest list or the lists collected during the trading day, the API defaults to the latest one.
	IsNew StockHotListDCIsNew `json:"is_new,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockHotListDCParams) validate() error {
	if err := validateDate(StockHotListDCAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if p.Market != "" && !slices.Contains(StockHotListDCMarkets, p.Market) {
		return fmt.Errorf("dc_hot: invalid market %q", p.Market)
	}
	if p.HotType != "" && !slices.Contains(StockHotListDCHotTypes, p.HotType) {
		return fmt.Errorf("dc_hot: invalid hot_type %q", p.HotType)
	}
	if p.IsNew != "" && !slices.Contains(StockHotListDCIsNews, p.IsNew) {
		return fmt.Errorf("dc_hot: invalid is_new %q", p.IsNew)
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockHotListDCFields, field) {
			return fmt.Errorf("dc_hot: unknown field %q", field)
		}
	}

	return nil
}

// StockHotListDCItem is one row of the dc_hot response.
type StockHotListDCItem struct {
	TradeDate    string  `json:"trade_date"`
	DataType     string  `json:"data_type"`
	TSCode       string  `json:"ts_code"`
	TSName       string  `json:"ts_name"`
	Rank         int     `json:"rank"`
	PctChange    float64 `json:"pct_change"`
	CurrentPrice float64 `json:"current_price"`
	RankTime     string  `json:"rank_time"`
}

// StockHotListDCList is a list of dc_hot rows.
type StockHotListDCList []*StockHotListDCItem

// HotListDC returns the hot lists of Dongfang Caifu, including the A share, the
// ETF, the Hong Kong and the US markets, the lists are collected four times
// during the trading day and four times after the market closes.
//
// API: dc_hot, see https://tushare.pro/document/2?doc_id=321.
// The API requires 8000 points and returns at most 2000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) HotListDC(ctx context.Context, params *StockHotListDCParams, opts ...*RequestOption) (StockHotListDCList, error) {
	if params == nil {
		params = &StockHotListDCParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockHotListDCAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockHotListDCList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
