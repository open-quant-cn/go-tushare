package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the limit_list_d response.
const (
	StockDailyPriceLimitListFieldTradeDate     = "trade_date"
	StockDailyPriceLimitListFieldTSCode        = "ts_code"
	StockDailyPriceLimitListFieldIndustry      = "industry"
	StockDailyPriceLimitListFieldName          = "name"
	StockDailyPriceLimitListFieldClose         = "close"
	StockDailyPriceLimitListFieldPctChg        = "pct_chg"
	StockDailyPriceLimitListFieldAmount        = "amount"
	StockDailyPriceLimitListFieldLimitAmount   = "limit_amount"
	StockDailyPriceLimitListFieldFloatMV       = "float_mv"
	StockDailyPriceLimitListFieldTotalMV       = "total_mv"
	StockDailyPriceLimitListFieldTurnoverRatio = "turnover_ratio"
	StockDailyPriceLimitListFieldFdAmount      = "fd_amount"
	StockDailyPriceLimitListFieldFirstTime     = "first_time"
	StockDailyPriceLimitListFieldLastTime      = "last_time"
	StockDailyPriceLimitListFieldOpenTimes     = "open_times"
	StockDailyPriceLimitListFieldUpStat        = "up_stat"
	StockDailyPriceLimitListFieldLimitTimes    = "limit_times"
	StockDailyPriceLimitListFieldLimit         = "limit"
)

// Values accepted by the limit_list_d API.
var StockDailyPriceLimitListFields = []string{
	StockDailyPriceLimitListFieldTradeDate,
	StockDailyPriceLimitListFieldTSCode,
	StockDailyPriceLimitListFieldIndustry,
	StockDailyPriceLimitListFieldName,
	StockDailyPriceLimitListFieldClose,
	StockDailyPriceLimitListFieldPctChg,
	StockDailyPriceLimitListFieldAmount,
	StockDailyPriceLimitListFieldLimitAmount,
	StockDailyPriceLimitListFieldFloatMV,
	StockDailyPriceLimitListFieldTotalMV,
	StockDailyPriceLimitListFieldTurnoverRatio,
	StockDailyPriceLimitListFieldFdAmount,
	StockDailyPriceLimitListFieldFirstTime,
	StockDailyPriceLimitListFieldLastTime,
	StockDailyPriceLimitListFieldOpenTimes,
	StockDailyPriceLimitListFieldUpStat,
	StockDailyPriceLimitListFieldLimitTimes,
	StockDailyPriceLimitListFieldLimit,
}

// StockDailyPriceLimitListAPIName is the name of the limit_list_d API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockDailyPriceLimitListAPIName = "limit_list_d"

// StockDailyPriceLimitListLimitType is the type of the price limit of the limit_list_d API.
type StockDailyPriceLimitListLimitType string

// Values accepted by StockDailyPriceLimitListLimitType.
const (
	StockDailyPriceLimitListLimitTypeUp     StockDailyPriceLimitListLimitType = "U"
	StockDailyPriceLimitListLimitTypeDown   StockDailyPriceLimitListLimitType = "D"
	StockDailyPriceLimitListLimitTypeBroken StockDailyPriceLimitListLimitType = "Z"
)

// StockDailyPriceLimitListLimitTypes are the limit types accepted by the limit_list_d API.
var StockDailyPriceLimitListLimitTypes = []StockDailyPriceLimitListLimitType{
	StockDailyPriceLimitListLimitTypeUp,
	StockDailyPriceLimitListLimitTypeDown,
	StockDailyPriceLimitListLimitTypeBroken,
}

// StockDailyPriceLimitListExchange is the exchange code of the limit_list_d API.
type StockDailyPriceLimitListExchange string

// Values accepted by StockDailyPriceLimitListExchange.
const (
	StockDailyPriceLimitListExchangeSH StockDailyPriceLimitListExchange = "SH"
	StockDailyPriceLimitListExchangeSZ StockDailyPriceLimitListExchange = "SZ"
	StockDailyPriceLimitListExchangeBJ StockDailyPriceLimitListExchange = "BJ"
)

// StockDailyPriceLimitListExchanges are the exchanges accepted by the limit_list_d API.
var StockDailyPriceLimitListExchanges = []StockDailyPriceLimitListExchange{
	StockDailyPriceLimitListExchangeSH,
	StockDailyPriceLimitListExchangeSZ,
	StockDailyPriceLimitListExchangeBJ,
}

// StockDailyPriceLimitListParams holds the input parameters of the limit_list_d API.
// Every parameter is optional.
type StockDailyPriceLimitListParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// LimitType selects the type of the price limit.
	LimitType StockDailyPriceLimitListLimitType `json:"limit_type,omitempty"`
	// Exchange selects the exchange of the stocks.
	Exchange StockDailyPriceLimitListExchange `json:"exchange,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockDailyPriceLimitListParams) validate() error {
	if err := validateDate(StockDailyPriceLimitListAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("limit_list_d: invalid ts_code %q", p.TSCode)
	}
	if p.LimitType != "" && !slices.Contains(StockDailyPriceLimitListLimitTypes, p.LimitType) {
		return fmt.Errorf("limit_list_d: invalid limit_type %q", p.LimitType)
	}
	if p.Exchange != "" && !slices.Contains(StockDailyPriceLimitListExchanges, p.Exchange) {
		return fmt.Errorf("limit_list_d: invalid exchange %q", p.Exchange)
	}
	if err := validateDate(StockDailyPriceLimitListAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockDailyPriceLimitListAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockDailyPriceLimitListFields, field) {
			return fmt.Errorf("limit_list_d: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyPriceLimitListItem is one row of the limit_list_d response.
type StockDailyPriceLimitListItem struct {
	TradeDate     string  `json:"trade_date"`
	TSCode        string  `json:"ts_code"`
	Industry      string  `json:"industry"`
	Name          string  `json:"name"`
	Close         float64 `json:"close"`
	PctChg        float64 `json:"pct_chg"`
	Amount        float64 `json:"amount"`
	LimitAmount   float64 `json:"limit_amount"`
	FloatMV       float64 `json:"float_mv"`
	TotalMV       float64 `json:"total_mv"`
	TurnoverRatio float64 `json:"turnover_ratio"`
	FdAmount      float64 `json:"fd_amount"`
	FirstTime     string  `json:"first_time"`
	LastTime      string  `json:"last_time"`
	OpenTimes     int     `json:"open_times"`
	UpStat        string  `json:"up_stat"`
	LimitTimes    int     `json:"limit_times"`
	Limit         string  `json:"limit"`
}

// StockDailyPriceLimitListList is a list of limit_list_d rows.
type StockDailyPriceLimitListList []*StockDailyPriceLimitListItem

// DailyPriceLimitList returns the daily price limit and broken board data of
// the A shares, the data starts in 2020 and does not cover the ST shares.
//
// API: limit_list_d, see https://tushare.pro/document/2?doc_id=298.
// The API requires 5000 points, which allows 200 requests per minute and
// 10000 requests per day, declared in apiRateLimits, 8000 points allow 500
// requests per minute and remove the limit on the total. It returns at most
// 2500 rows per request. It documents no limit and offset, so the request is
// not paginated.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyPriceLimitList(ctx context.Context, params *StockDailyPriceLimitListParams, opts ...*RequestOption) (StockDailyPriceLimitListList, error) {
	if params == nil {
		params = &StockDailyPriceLimitListParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockDailyPriceLimitListAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyPriceLimitListList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
