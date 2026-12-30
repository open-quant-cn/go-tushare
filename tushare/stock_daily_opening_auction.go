package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the stk_auction response.
const (
	StockDailyOpeningAuctionFieldTSCode       = "ts_code"
	StockDailyOpeningAuctionFieldTradeDate    = "trade_date"
	StockDailyOpeningAuctionFieldVol          = "vol"
	StockDailyOpeningAuctionFieldPrice        = "price"
	StockDailyOpeningAuctionFieldAmount       = "amount"
	StockDailyOpeningAuctionFieldPreClose     = "pre_close"
	StockDailyOpeningAuctionFieldTurnoverRate = "turnover_rate"
	StockDailyOpeningAuctionFieldVolumeRatio  = "volume_ratio"
	StockDailyOpeningAuctionFieldFloatShare   = "float_share"
)

// Values accepted by the stk_auction API.
var (
	StockDailyOpeningAuctionFields = []string{
		StockDailyOpeningAuctionFieldTSCode,
		StockDailyOpeningAuctionFieldTradeDate,
		StockDailyOpeningAuctionFieldVol,
		StockDailyOpeningAuctionFieldPrice,
		StockDailyOpeningAuctionFieldAmount,
		StockDailyOpeningAuctionFieldPreClose,
		StockDailyOpeningAuctionFieldTurnoverRate,
		StockDailyOpeningAuctionFieldVolumeRatio,
		StockDailyOpeningAuctionFieldFloatShare,
	}
)

// StockDailyOpeningAuctionAPIName is the name of the stk_auction API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockDailyOpeningAuctionAPIName = "stk_auction"

// StockDailyOpeningAuctionParams holds the input parameters of the
// stk_auction API. Every parameter is optional.
type StockDailyOpeningAuctionParams struct {
	// TSCode is the TS stock code.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockDailyOpeningAuctionParams) validate() error {
	if err := validateDate(StockDailyOpeningAuctionAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(StockDailyOpeningAuctionAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockDailyOpeningAuctionAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockDailyOpeningAuctionFields, field) {
			return fmt.Errorf("stk_auction: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyOpeningAuctionItem is one row of the stk_auction response.
type StockDailyOpeningAuctionItem struct {
	TSCode       string  `json:"ts_code"`
	TradeDate    string  `json:"trade_date"`
	Vol          int     `json:"vol"`
	Price        float64 `json:"price"`
	Amount       float64 `json:"amount"`
	PreClose     float64 `json:"pre_close"`
	TurnoverRate float64 `json:"turnover_rate"`
	VolumeRatio  float64 `json:"volume_ratio"`
	FloatShare   float64 `json:"float_share"`
}

// StockDailyOpeningAuctionList is a list of stk_auction rows.
type StockDailyOpeningAuctionList []*StockDailyOpeningAuctionItem

// DailyOpeningAuction returns the call auction trades of the stocks and the
// ETFs of a day.
//
// API: stk_auction, see https://tushare.pro/document/2?doc_id=369.
// The API requires a separately granted permission and returns at most 8000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The documentation types price as an integer, it is decoded as a float
// because it is an average price.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyOpeningAuction(ctx context.Context, params *StockDailyOpeningAuctionParams, opts ...*RequestOption) (StockDailyOpeningAuctionList, error) {
	if params == nil {
		params = &StockDailyOpeningAuctionParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockDailyOpeningAuctionAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyOpeningAuctionList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
