package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the slb_len response.
const (
	StockDailyMarginRefinancingSummaryFieldTradeDate   = "trade_date"
	StockDailyMarginRefinancingSummaryFieldOb          = "ob"
	StockDailyMarginRefinancingSummaryFieldAucAmount   = "auc_amount"
	StockDailyMarginRefinancingSummaryFieldRepoAmount  = "repo_amount"
	StockDailyMarginRefinancingSummaryFieldRepayAmount = "repay_amount"
	StockDailyMarginRefinancingSummaryFieldCb          = "cb"
)

// Values accepted by the slb_len API.
var StockDailyMarginRefinancingSummaryFields = []string{
	StockDailyMarginRefinancingSummaryFieldTradeDate,
	StockDailyMarginRefinancingSummaryFieldOb,
	StockDailyMarginRefinancingSummaryFieldAucAmount,
	StockDailyMarginRefinancingSummaryFieldRepoAmount,
	StockDailyMarginRefinancingSummaryFieldRepayAmount,
	StockDailyMarginRefinancingSummaryFieldCb,
}

// StockDailyMarginRefinancingSummaryAPIName is the name of the slb_len API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockDailyMarginRefinancingSummaryAPIName = "slb_len"

// StockDailyMarginRefinancingSummaryParams holds the input parameters of the slb_len API.
// Every parameter is optional.
type StockDailyMarginRefinancingSummaryParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockDailyMarginRefinancingSummaryParams) validate() error {
	if err := validateDate(StockDailyMarginRefinancingSummaryAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(StockDailyMarginRefinancingSummaryAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockDailyMarginRefinancingSummaryAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockDailyMarginRefinancingSummaryFields, field) {
			return fmt.Errorf("slb_len: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyMarginRefinancingSummaryItem is one row of the slb_len response.
type StockDailyMarginRefinancingSummaryItem struct {
	TradeDate   string  `json:"trade_date"`
	Ob          float64 `json:"ob"`
	AucAmount   float64 `json:"auc_amount"`
	RepoAmount  float64 `json:"repo_amount"`
	RepayAmount float64 `json:"repay_amount"`
	Cb          float64 `json:"cb"`
}

// StockDailyMarginRefinancingSummaryList is a list of slb_len rows.
type StockDailyMarginRefinancingSummaryList []*StockDailyMarginRefinancingSummaryItem

// DailyMarginRefinancingSummary returns the daily summary of the refinancing
// of the securities lending.
//
// API: slb_len, see https://tushare.pro/document/2?doc_id=331.
// The API requires 2000 points, which allow 200 requests per minute, declared
// in apiRateLimits, 5000 points allow 500 requests per minute. It returns at
// most 5000 rows per request. It documents no limit and offset, so the
// request is not paginated.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyMarginRefinancingSummary(ctx context.Context, params *StockDailyMarginRefinancingSummaryParams, opts ...*RequestOption) (StockDailyMarginRefinancingSummaryList, error) {
	if params == nil {
		params = &StockDailyMarginRefinancingSummaryParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockDailyMarginRefinancingSummaryAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyMarginRefinancingSummaryList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
