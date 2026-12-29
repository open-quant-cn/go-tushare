package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the kpl_list response.
const (
	StockDailyPriceLimitListKPLFieldTSCode       = "ts_code"
	StockDailyPriceLimitListKPLFieldName         = "name"
	StockDailyPriceLimitListKPLFieldTradeDate    = "trade_date"
	StockDailyPriceLimitListKPLFieldLuTime       = "lu_time"
	StockDailyPriceLimitListKPLFieldLdTime       = "ld_time"
	StockDailyPriceLimitListKPLFieldOpenTime     = "open_time"
	StockDailyPriceLimitListKPLFieldLastTime     = "last_time"
	StockDailyPriceLimitListKPLFieldLuDesc       = "lu_desc"
	StockDailyPriceLimitListKPLFieldTag          = "tag"
	StockDailyPriceLimitListKPLFieldTheme        = "theme"
	StockDailyPriceLimitListKPLFieldNetChange    = "net_change"
	StockDailyPriceLimitListKPLFieldBidAmount    = "bid_amount"
	StockDailyPriceLimitListKPLFieldStatus       = "status"
	StockDailyPriceLimitListKPLFieldBidChange    = "bid_change"
	StockDailyPriceLimitListKPLFieldBidTurnover  = "bid_turnover"
	StockDailyPriceLimitListKPLFieldLuBidVol     = "lu_bid_vol"
	StockDailyPriceLimitListKPLFieldPctChg       = "pct_chg"
	StockDailyPriceLimitListKPLFieldBidPctChg    = "bid_pct_chg"
	StockDailyPriceLimitListKPLFieldRtPctChg     = "rt_pct_chg"
	StockDailyPriceLimitListKPLFieldLimitOrder   = "limit_order"
	StockDailyPriceLimitListKPLFieldAmount       = "amount"
	StockDailyPriceLimitListKPLFieldTurnoverRate = "turnover_rate"
	StockDailyPriceLimitListKPLFieldFreeFloat    = "free_float"
	StockDailyPriceLimitListKPLFieldLuLimitOrder = "lu_limit_order"
	StockDailyPriceLimitListKPLFieldInsertTime   = "insert_time"
)

// Values accepted by the kpl_list API.
var stockDailyPriceLimitListKPLFields = []string{
	StockDailyPriceLimitListKPLFieldTSCode,
	StockDailyPriceLimitListKPLFieldName,
	StockDailyPriceLimitListKPLFieldTradeDate,
	StockDailyPriceLimitListKPLFieldLuTime,
	StockDailyPriceLimitListKPLFieldLdTime,
	StockDailyPriceLimitListKPLFieldOpenTime,
	StockDailyPriceLimitListKPLFieldLastTime,
	StockDailyPriceLimitListKPLFieldLuDesc,
	StockDailyPriceLimitListKPLFieldTag,
	StockDailyPriceLimitListKPLFieldTheme,
	StockDailyPriceLimitListKPLFieldNetChange,
	StockDailyPriceLimitListKPLFieldBidAmount,
	StockDailyPriceLimitListKPLFieldStatus,
	StockDailyPriceLimitListKPLFieldBidChange,
	StockDailyPriceLimitListKPLFieldBidTurnover,
	StockDailyPriceLimitListKPLFieldLuBidVol,
	StockDailyPriceLimitListKPLFieldPctChg,
	StockDailyPriceLimitListKPLFieldBidPctChg,
	StockDailyPriceLimitListKPLFieldRtPctChg,
	StockDailyPriceLimitListKPLFieldLimitOrder,
	StockDailyPriceLimitListKPLFieldAmount,
	StockDailyPriceLimitListKPLFieldTurnoverRate,
	StockDailyPriceLimitListKPLFieldFreeFloat,
	StockDailyPriceLimitListKPLFieldLuLimitOrder,
	StockDailyPriceLimitListKPLFieldInsertTime,
}

// stockDailyPriceLimitListKPLAPIName is the name of the kpl_list API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockDailyPriceLimitListKPLAPIName = "kpl_list"

// StockDailyPriceLimitListKPLTag is the type of the list of the kpl_list API.
type StockDailyPriceLimitListKPLTag string

// Values accepted by StockDailyPriceLimitListKPLTag.
const (
	StockDailyPriceLimitListKPLTagLimitUp        StockDailyPriceLimitListKPLTag = "涨停"
	StockDailyPriceLimitListKPLTagBroken         StockDailyPriceLimitListKPLTag = "炸板"
	StockDailyPriceLimitListKPLTagLimitDown      StockDailyPriceLimitListKPLTag = "跌停"
	StockDailyPriceLimitListKPLTagNaturalLimitUp StockDailyPriceLimitListKPLTag = "自然涨停"
	StockDailyPriceLimitListKPLTagBidding        StockDailyPriceLimitListKPLTag = "竞价"
)

// stockDailyPriceLimitListKPLTags are the list types accepted by the kpl_list API.
var stockDailyPriceLimitListKPLTags = []StockDailyPriceLimitListKPLTag{
	StockDailyPriceLimitListKPLTagLimitUp,
	StockDailyPriceLimitListKPLTagBroken,
	StockDailyPriceLimitListKPLTagLimitDown,
	StockDailyPriceLimitListKPLTagNaturalLimitUp,
	StockDailyPriceLimitListKPLTagBidding,
}

// StockDailyPriceLimitListKPLParams holds the input parameters of the kpl_list API.
// Every parameter is optional.
type StockDailyPriceLimitListKPLParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// Tag selects the type of the list, the API defaults to the limit up list.
	Tag StockDailyPriceLimitListKPLTag `json:"tag,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockDailyPriceLimitListKPLParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("kpl_list: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(stockDailyPriceLimitListKPLAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if p.Tag != "" && !slices.Contains(stockDailyPriceLimitListKPLTags, p.Tag) {
		return fmt.Errorf("kpl_list: invalid tag %q", p.Tag)
	}
	if err := validateDate(stockDailyPriceLimitListKPLAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockDailyPriceLimitListKPLAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockDailyPriceLimitListKPLFields, field) {
			return fmt.Errorf("kpl_list: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyPriceLimitListKPLItem is one row of the kpl_list response.
type StockDailyPriceLimitListKPLItem struct {
	TSCode       string  `json:"ts_code"`
	Name         string  `json:"name"`
	TradeDate    string  `json:"trade_date"`
	LuTime       string  `json:"lu_time"`
	LdTime       string  `json:"ld_time"`
	OpenTime     string  `json:"open_time"`
	LastTime     string  `json:"last_time"`
	LuDesc       string  `json:"lu_desc"`
	Tag          string  `json:"tag"`
	Theme        string  `json:"theme"`
	NetChange    float64 `json:"net_change"`
	BidAmount    float64 `json:"bid_amount"`
	Status       string  `json:"status"`
	BidChange    float64 `json:"bid_change"`
	BidTurnover  float64 `json:"bid_turnover"`
	LuBidVol     float64 `json:"lu_bid_vol"`
	PctChg       float64 `json:"pct_chg"`
	BidPctChg    float64 `json:"bid_pct_chg"`
	RtPctChg     float64 `json:"rt_pct_chg"`
	LimitOrder   float64 `json:"limit_order"`
	Amount       float64 `json:"amount"`
	TurnoverRate float64 `json:"turnover_rate"`
	FreeFloat    float64 `json:"free_float"`
	LuLimitOrder float64 `json:"lu_limit_order"`
	InsertTime   string  `json:"insert_time"`
}

// StockDailyPriceLimitListKPLList is a list of kpl_list rows.
type StockDailyPriceLimitListKPLList []*StockDailyPriceLimitListKPLItem

// DailyPriceLimitListKPL returns the limit up, limit down and broken board
// lists of the KPL data, the data of the previous trading day is updated at
// 6:00 every trading day.
//
// API: kpl_list, see https://tushare.pro/document/2?doc_id=347.
// The API requires 5000 points, which allows 200 requests per minute and
// 10000 requests per day, declared in apiRateLimits, 8000 points allow 500
// requests per minute and remove the limit on the total. It returns at most
// 8000 rows per request. It documents no limit and offset, so the request is
// not paginated.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyPriceLimitListKPL(ctx context.Context, params *StockDailyPriceLimitListKPLParams, opts ...*RequestOption) (StockDailyPriceLimitListKPLList, error) {
	if params == nil {
		params = &StockDailyPriceLimitListKPLParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockDailyPriceLimitListKPLAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyPriceLimitListKPLList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
