package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the ths_hot response.
const (
	StockHotListTHSFieldTradeDate    = "trade_date"
	StockHotListTHSFieldDataType     = "data_type"
	StockHotListTHSFieldTSCode       = "ts_code"
	StockHotListTHSFieldTSName       = "ts_name"
	StockHotListTHSFieldRank         = "rank"
	StockHotListTHSFieldPctChange    = "pct_change"
	StockHotListTHSFieldCurrentPrice = "current_price"
	StockHotListTHSFieldConcept      = "concept"
	StockHotListTHSFieldRankReason   = "rank_reason"
	StockHotListTHSFieldHot          = "hot"
	StockHotListTHSFieldRankTime     = "rank_time"
)

// Values accepted by the ths_hot API.
var StockHotListTHSFields = []string{
	StockHotListTHSFieldTradeDate,
	StockHotListTHSFieldDataType,
	StockHotListTHSFieldTSCode,
	StockHotListTHSFieldTSName,
	StockHotListTHSFieldRank,
	StockHotListTHSFieldPctChange,
	StockHotListTHSFieldCurrentPrice,
	StockHotListTHSFieldConcept,
	StockHotListTHSFieldRankReason,
	StockHotListTHSFieldHot,
	StockHotListTHSFieldRankTime,
}

// StockHotListTHSAPIName is the name of the ths_hot API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockHotListTHSAPIName = "ths_hot"

// StockHotListTHSMarket is the market of the hot list of the ths_hot API.
type StockHotListTHSMarket string

// Values accepted by StockHotListTHSMarket.
const (
	StockHotListTHSMarketHotStock        StockHotListTHSMarket = "热股"
	StockHotListTHSMarketETF             StockHotListTHSMarket = "ETF"
	StockHotListTHSMarketConvertibleBond StockHotListTHSMarket = "可转债"
	StockHotListTHSMarketIndustry        StockHotListTHSMarket = "行业板块"
	StockHotListTHSMarketConcept         StockHotListTHSMarket = "概念板块"
	StockHotListTHSMarketFutures         StockHotListTHSMarket = "期货"
	StockHotListTHSMarketHK              StockHotListTHSMarket = "港股"
	StockHotListTHSMarketHotFund         StockHotListTHSMarket = "热基"
	StockHotListTHSMarketUS              StockHotListTHSMarket = "美股"
)

// StockHotListTHSMarkets are the markets accepted by the ths_hot API.
var StockHotListTHSMarkets = []StockHotListTHSMarket{
	StockHotListTHSMarketHotStock,
	StockHotListTHSMarketETF,
	StockHotListTHSMarketConvertibleBond,
	StockHotListTHSMarketIndustry,
	StockHotListTHSMarketConcept,
	StockHotListTHSMarketFutures,
	StockHotListTHSMarketHK,
	StockHotListTHSMarketHotFund,
	StockHotListTHSMarketUS,
}

// StockHotListTHSIsNew reports whether the hot list is the latest one of the ths_hot API.
type StockHotListTHSIsNew string

// Values accepted by StockHotListTHSIsNew.
const (
	StockHotListTHSIsNewYes StockHotListTHSIsNew = "Y"
	StockHotListTHSIsNewNo  StockHotListTHSIsNew = "N"
)

// StockHotListTHSIsNews are the values accepted by the is_new parameter of the ths_hot API.
var StockHotListTHSIsNews = []StockHotListTHSIsNew{
	StockHotListTHSIsNewYes,
	StockHotListTHSIsNewNo,
}

// StockHotListTHSParams holds the input parameters of the ths_hot API.
// Every parameter is optional.
type StockHotListTHSParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// TSCode is the code of the security, the API covers several markets, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// Market selects the market of the hot list.
	Market StockHotListTHSMarket `json:"market,omitempty"`
	// IsNew selects the latest list or the lists collected during the trading day, the API defaults to the latest one.
	IsNew StockHotListTHSIsNew `json:"is_new,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockHotListTHSParams) validate() error {
	if err := validateDate(StockHotListTHSAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if p.Market != "" && !slices.Contains(StockHotListTHSMarkets, p.Market) {
		return fmt.Errorf("ths_hot: invalid market %q", p.Market)
	}
	if p.IsNew != "" && !slices.Contains(StockHotListTHSIsNews, p.IsNew) {
		return fmt.Errorf("ths_hot: invalid is_new %q", p.IsNew)
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockHotListTHSFields, field) {
			return fmt.Errorf("ths_hot: unknown field %q", field)
		}
	}

	return nil
}

// StockHotListTHSItem is one row of the ths_hot response.
type StockHotListTHSItem struct {
	TradeDate    string  `json:"trade_date"`
	DataType     string  `json:"data_type"`
	TSCode       string  `json:"ts_code"`
	TSName       string  `json:"ts_name"`
	Rank         int     `json:"rank"`
	PctChange    float64 `json:"pct_change"`
	CurrentPrice float64 `json:"current_price"`
	Concept      string  `json:"concept"`
	RankReason   string  `json:"rank_reason"`
	Hot          float64 `json:"hot"`
	RankTime     string  `json:"rank_time"`
}

// StockHotListTHSList is a list of ths_hot rows.
type StockHotListTHSList []*StockHotListTHSItem

// HotListTHS returns the hot lists of Tonghuashun, including the hot stocks, the
// concept boards, the ETFs, the convertible bonds and the Hong Kong and US
// markets, the lists are collected four times during the trading day and four
// times after the market closes.
//
// API: ths_hot, see https://tushare.pro/document/2?doc_id=320.
// The API requires 6000 points and returns at most 2000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) HotListTHS(ctx context.Context, params *StockHotListTHSParams, opts ...*RequestOption) (StockHotListTHSList, error) {
	if params == nil {
		params = &StockHotListTHSParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockHotListTHSAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockHotListTHSList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
