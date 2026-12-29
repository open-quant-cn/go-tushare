package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fut_rcpt_mat response.
const (
	FuturesWarehouseReceiptMaturityFieldTradeDate    = "trade_date"
	FuturesWarehouseReceiptMaturityFieldExchange     = "exchange"
	FuturesWarehouseReceiptMaturityFieldFutCode      = "fut_code"
	FuturesWarehouseReceiptMaturityFieldFutName      = "fut_name"
	FuturesWarehouseReceiptMaturityFieldUnit         = "unit"
	FuturesWarehouseReceiptMaturityFieldCurMonth     = "cur_month"
	FuturesWarehouseReceiptMaturityFieldNextMonth    = "next_month"
	FuturesWarehouseReceiptMaturityFieldNextTwoMonth = "next_two_month"
)

// Values accepted by the fut_rcpt_mat API.
var (
	futuresWarehouseReceiptMaturityFields = []string{
		FuturesWarehouseReceiptMaturityFieldTradeDate,
		FuturesWarehouseReceiptMaturityFieldExchange,
		FuturesWarehouseReceiptMaturityFieldFutCode,
		FuturesWarehouseReceiptMaturityFieldFutName,
		FuturesWarehouseReceiptMaturityFieldUnit,
		FuturesWarehouseReceiptMaturityFieldCurMonth,
		FuturesWarehouseReceiptMaturityFieldNextMonth,
		FuturesWarehouseReceiptMaturityFieldNextTwoMonth,
	}
)

// futuresWarehouseReceiptMaturityAPIName is the name of the fut_rcpt_mat API, it also keys the
// rate limit declared by the API in apiRateLimits.
const futuresWarehouseReceiptMaturityAPIName = "fut_rcpt_mat"

// FuturesWarehouseReceiptMaturityParams holds the input parameters of the
// fut_rcpt_mat API. Every parameter is optional.
type FuturesWarehouseReceiptMaturityParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// TSCode is the code of the futures product, for example AD.
	TSCode string `json:"ts_code,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FuturesWarehouseReceiptMaturityParams) validate() error {
	if err := validateDate(futuresWarehouseReceiptMaturityAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(futuresWarehouseReceiptMaturityAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(futuresWarehouseReceiptMaturityAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(futuresWarehouseReceiptMaturityFields, field) {
			return fmt.Errorf("fut_rcpt_mat: unknown field %q", field)
		}
	}

	return nil
}

// FuturesWarehouseReceiptMaturityItem is one row of the fut_rcpt_mat response.
type FuturesWarehouseReceiptMaturityItem struct {
	TradeDate    string   `json:"trade_date"`
	Exchange     Exchange `json:"exchange"`
	FutCode      string   `json:"fut_code"`
	FutName      string   `json:"fut_name"`
	Unit         string   `json:"unit"`
	CurMonth     float64  `json:"cur_month"`
	NextMonth    float64  `json:"next_month"`
	NextTwoMonth float64  `json:"next_two_month"`
}

// FuturesWarehouseReceiptMaturityList is a list of fut_rcpt_mat rows.
type FuturesWarehouseReceiptMaturityList []*FuturesWarehouseReceiptMaturityItem

// FuturesWarehouseReceiptMaturity returns the number of the standard
// warehouse receipts of the Shanghai Futures Exchange that expire in the
// current month and in the two following months.
//
// API: fut_rcpt_mat, see https://tushare.pro/document/2?doc_id=496.
// The API requires 5000 points and returns at most 3000 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FuturesAPI) FuturesWarehouseReceiptMaturity(ctx context.Context, params *FuturesWarehouseReceiptMaturityParams, opts ...*RequestOption) (FuturesWarehouseReceiptMaturityList, error) {
	if params == nil {
		params = &FuturesWarehouseReceiptMaturityParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: futuresWarehouseReceiptMaturityAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FuturesWarehouseReceiptMaturityList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
