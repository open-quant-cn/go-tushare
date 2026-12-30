package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the etf_auction response.
const (
	FundETFDailyAuctionFieldTSCode      = "ts_code"
	FundETFDailyAuctionFieldTradeDate   = "trade_date"
	FundETFDailyAuctionFieldVol         = "vol"
	FundETFDailyAuctionFieldPrice       = "price"
	FundETFDailyAuctionFieldAmount      = "amount"
	FundETFDailyAuctionFieldPreClose    = "pre_close"
	FundETFDailyAuctionFieldVolumeRatio = "volume_ratio"
)

// Values accepted by the etf_auction API.
var (
	FundETFDailyAuctionFields = []string{
		FundETFDailyAuctionFieldTSCode,
		FundETFDailyAuctionFieldTradeDate,
		FundETFDailyAuctionFieldVol,
		FundETFDailyAuctionFieldPrice,
		FundETFDailyAuctionFieldAmount,
		FundETFDailyAuctionFieldPreClose,
		FundETFDailyAuctionFieldVolumeRatio,
	}
)

// FundETFDailyAuctionAPIName is the name of the etf_auction API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FundETFDailyAuctionAPIName = "etf_auction"

// FundETFDailyAuctionParams holds the input parameters of the etf_auction
// API. Every parameter is optional.
type FundETFDailyAuctionParams struct {
	// TSCode is the ETF code.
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
func (p *FundETFDailyAuctionParams) validate() error {
	if err := validateDate(FundETFDailyAuctionAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(FundETFDailyAuctionAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(FundETFDailyAuctionAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(FundETFDailyAuctionFields, field) {
			return fmt.Errorf("etf_auction: unknown field %q", field)
		}
	}

	return nil
}

// FundETFDailyAuctionItem is one row of the etf_auction response.
type FundETFDailyAuctionItem struct {
	TSCode      string  `json:"ts_code"`
	TradeDate   string  `json:"trade_date"`
	Vol         int     `json:"vol"`
	Price       float64 `json:"price"`
	Amount      float64 `json:"amount"`
	PreClose    float64 `json:"pre_close"`
	VolumeRatio float64 `json:"volume_ratio"`
}

// FundETFDailyAuctionList is a list of etf_auction rows.
type FundETFDailyAuctionList []*FundETFDailyAuctionItem

// ETFDailyAuction returns the call auction trades of the ETFs of a day.
//
// API: etf_auction, see https://tushare.pro/document/2?doc_id=493.
// The API requires a separately granted permission and returns at most 3000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) ETFDailyAuction(ctx context.Context, params *FundETFDailyAuctionParams, opts ...*RequestOption) (FundETFDailyAuctionList, error) {
	if params == nil {
		params = &FundETFDailyAuctionParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FundETFDailyAuctionAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundETFDailyAuctionList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
