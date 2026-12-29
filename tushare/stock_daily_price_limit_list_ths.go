package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the limit_list_ths response.
const (
	StockDailyPriceLimitListTHSFieldTradeDate      = "trade_date"
	StockDailyPriceLimitListTHSFieldTSCode         = "ts_code"
	StockDailyPriceLimitListTHSFieldName           = "name"
	StockDailyPriceLimitListTHSFieldPrice          = "price"
	StockDailyPriceLimitListTHSFieldPctChg         = "pct_chg"
	StockDailyPriceLimitListTHSFieldOpenNum        = "open_num"
	StockDailyPriceLimitListTHSFieldLuDesc         = "lu_desc"
	StockDailyPriceLimitListTHSFieldLimitType      = "limit_type"
	StockDailyPriceLimitListTHSFieldTag            = "tag"
	StockDailyPriceLimitListTHSFieldStatus         = "status"
	StockDailyPriceLimitListTHSFieldFirstLuTime    = "first_lu_time"
	StockDailyPriceLimitListTHSFieldLastLuTime     = "last_lu_time"
	StockDailyPriceLimitListTHSFieldFirstLdTime    = "first_ld_time"
	StockDailyPriceLimitListTHSFieldLastLdTime     = "last_ld_time"
	StockDailyPriceLimitListTHSFieldLimitOrder     = "limit_order"
	StockDailyPriceLimitListTHSFieldLimitAmount    = "limit_amount"
	StockDailyPriceLimitListTHSFieldTurnoverRate   = "turnover_rate"
	StockDailyPriceLimitListTHSFieldFreeFloat      = "free_float"
	StockDailyPriceLimitListTHSFieldLuLimitOrder   = "lu_limit_order"
	StockDailyPriceLimitListTHSFieldLimitUpSucRate = "limit_up_suc_rate"
	StockDailyPriceLimitListTHSFieldTurnover       = "turnover"
	StockDailyPriceLimitListTHSFieldRiseRate       = "rise_rate"
	StockDailyPriceLimitListTHSFieldSumFloat       = "sum_float"
	StockDailyPriceLimitListTHSFieldMarketType     = "market_type"
)

// Values accepted by the limit_list_ths API.
var stockDailyPriceLimitListTHSFields = []string{
	StockDailyPriceLimitListTHSFieldTradeDate,
	StockDailyPriceLimitListTHSFieldTSCode,
	StockDailyPriceLimitListTHSFieldName,
	StockDailyPriceLimitListTHSFieldPrice,
	StockDailyPriceLimitListTHSFieldPctChg,
	StockDailyPriceLimitListTHSFieldOpenNum,
	StockDailyPriceLimitListTHSFieldLuDesc,
	StockDailyPriceLimitListTHSFieldLimitType,
	StockDailyPriceLimitListTHSFieldTag,
	StockDailyPriceLimitListTHSFieldStatus,
	StockDailyPriceLimitListTHSFieldFirstLuTime,
	StockDailyPriceLimitListTHSFieldLastLuTime,
	StockDailyPriceLimitListTHSFieldFirstLdTime,
	StockDailyPriceLimitListTHSFieldLastLdTime,
	StockDailyPriceLimitListTHSFieldLimitOrder,
	StockDailyPriceLimitListTHSFieldLimitAmount,
	StockDailyPriceLimitListTHSFieldTurnoverRate,
	StockDailyPriceLimitListTHSFieldFreeFloat,
	StockDailyPriceLimitListTHSFieldLuLimitOrder,
	StockDailyPriceLimitListTHSFieldLimitUpSucRate,
	StockDailyPriceLimitListTHSFieldTurnover,
	StockDailyPriceLimitListTHSFieldRiseRate,
	StockDailyPriceLimitListTHSFieldSumFloat,
	StockDailyPriceLimitListTHSFieldMarketType,
}

// stockDailyPriceLimitListTHSAPIName is the name of the limit_list_ths API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockDailyPriceLimitListTHSAPIName = "limit_list_ths"

// StockDailyPriceLimitListTHSLimitType is the pool of the list of the limit_list_ths API.
type StockDailyPriceLimitListTHSLimitType string

// Values accepted by StockDailyPriceLimitListTHSLimitType.
const (
	StockDailyPriceLimitListTHSLimitTypeLimitUpPool     StockDailyPriceLimitListTHSLimitType = "涨停池"
	StockDailyPriceLimitListTHSLimitTypeConsecutivePool StockDailyPriceLimitListTHSLimitType = "连扳池"
	StockDailyPriceLimitListTHSLimitTypeRushLimitUpPool StockDailyPriceLimitListTHSLimitType = "冲刺涨停"
	StockDailyPriceLimitListTHSLimitTypeBrokenPool      StockDailyPriceLimitListTHSLimitType = "炸板池"
	StockDailyPriceLimitListTHSLimitTypeLimitDownPool   StockDailyPriceLimitListTHSLimitType = "跌停池"
)

// stockDailyPriceLimitListTHSLimitTypes are the pools accepted by the limit_list_ths API.
var stockDailyPriceLimitListTHSLimitTypes = []StockDailyPriceLimitListTHSLimitType{
	StockDailyPriceLimitListTHSLimitTypeLimitUpPool,
	StockDailyPriceLimitListTHSLimitTypeConsecutivePool,
	StockDailyPriceLimitListTHSLimitTypeRushLimitUpPool,
	StockDailyPriceLimitListTHSLimitTypeBrokenPool,
	StockDailyPriceLimitListTHSLimitTypeLimitDownPool,
}

// StockDailyPriceLimitListTHSMarket is the board of the stocks of the limit_list_ths API.
type StockDailyPriceLimitListTHSMarket string

// Values accepted by StockDailyPriceLimitListTHSMarket.
const (
	StockDailyPriceLimitListTHSMarketHS   StockDailyPriceLimitListTHSMarket = "HS"
	StockDailyPriceLimitListTHSMarketGEM  StockDailyPriceLimitListTHSMarket = "GEM"
	StockDailyPriceLimitListTHSMarketSTAR StockDailyPriceLimitListTHSMarket = "STAR"
)

// stockDailyPriceLimitListTHSMarkets are the boards accepted by the limit_list_ths API.
var stockDailyPriceLimitListTHSMarkets = []StockDailyPriceLimitListTHSMarket{
	StockDailyPriceLimitListTHSMarketHS,
	StockDailyPriceLimitListTHSMarketGEM,
	StockDailyPriceLimitListTHSMarketSTAR,
}

// StockDailyPriceLimitListTHSParams holds the input parameters of the limit_list_ths API.
// Every parameter is optional.
type StockDailyPriceLimitListTHSParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// LimitType selects the pool of the list, the API defaults to the limit up pool.
	LimitType StockDailyPriceLimitListTHSLimitType `json:"limit_type,omitempty"`
	// Market selects the board of the stocks.
	Market StockDailyPriceLimitListTHSMarket `json:"market,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockDailyPriceLimitListTHSParams) validate() error {
	if err := validateDate(stockDailyPriceLimitListTHSAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("limit_list_ths: invalid ts_code %q", p.TSCode)
	}
	if p.LimitType != "" && !slices.Contains(stockDailyPriceLimitListTHSLimitTypes, p.LimitType) {
		return fmt.Errorf("limit_list_ths: invalid limit_type %q", p.LimitType)
	}
	if p.Market != "" && !slices.Contains(stockDailyPriceLimitListTHSMarkets, p.Market) {
		return fmt.Errorf("limit_list_ths: invalid market %q", p.Market)
	}
	if err := validateDate(stockDailyPriceLimitListTHSAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockDailyPriceLimitListTHSAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockDailyPriceLimitListTHSFields, field) {
			return fmt.Errorf("limit_list_ths: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyPriceLimitListTHSItem is one row of the limit_list_ths response.
type StockDailyPriceLimitListTHSItem struct {
	TradeDate      string  `json:"trade_date"`
	TSCode         string  `json:"ts_code"`
	Name           string  `json:"name"`
	Price          float64 `json:"price"`
	PctChg         float64 `json:"pct_chg"`
	OpenNum        int     `json:"open_num"`
	LuDesc         string  `json:"lu_desc"`
	LimitType      string  `json:"limit_type"`
	Tag            string  `json:"tag"`
	Status         string  `json:"status"`
	FirstLuTime    string  `json:"first_lu_time"`
	LastLuTime     string  `json:"last_lu_time"`
	FirstLdTime    string  `json:"first_ld_time"`
	LastLdTime     string  `json:"last_ld_time"`
	LimitOrder     float64 `json:"limit_order"`
	LimitAmount    float64 `json:"limit_amount"`
	TurnoverRate   float64 `json:"turnover_rate"`
	FreeFloat      float64 `json:"free_float"`
	LuLimitOrder   float64 `json:"lu_limit_order"`
	LimitUpSucRate float64 `json:"limit_up_suc_rate"`
	Turnover       float64 `json:"turnover"`
	RiseRate       float64 `json:"rise_rate"`
	SumFloat       float64 `json:"sum_float"`
	MarketType     string  `json:"market_type"`
}

// StockDailyPriceLimitListTHSList is a list of limit_list_ths rows.
type StockDailyPriceLimitListTHSList []*StockDailyPriceLimitListTHSItem

// DailyPriceLimitListTHS returns the daily price limit lists of Tonghuashun,
// the data starts on 20231101 and is updated around 16:00 every day.
//
// API: limit_list_ths, see https://tushare.pro/document/2?doc_id=355.
// The API requires 8000 points, which allows 500 requests per minute and no
// limit on the total, declared in apiRateLimits. It returns at most 4000 rows
// per request. It documents no limit and offset, so the request is not
// paginated.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyPriceLimitListTHS(ctx context.Context, params *StockDailyPriceLimitListTHSParams, opts ...*RequestOption) (StockDailyPriceLimitListTHSList, error) {
	if params == nil {
		params = &StockDailyPriceLimitListTHSParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockDailyPriceLimitListTHSAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyPriceLimitListTHSList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
