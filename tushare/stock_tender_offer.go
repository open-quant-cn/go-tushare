package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the tender_offer response.
const (
	StockTenderOfferFieldTSCode          = "ts_code"
	StockTenderOfferFieldTradeDate       = "trade_date"
	StockTenderOfferFieldExchange        = "exchange"
	StockTenderOfferFieldOfferCode       = "offer_code"
	StockTenderOfferFieldBizType         = "biz_type"
	StockTenderOfferFieldOfferType       = "offer_type"
	StockTenderOfferFieldAcquirer        = "acquirer"
	StockTenderOfferFieldStartDate       = "start_date"
	StockTenderOfferFieldEndDate         = "end_date"
	StockTenderOfferFieldResidual        = "residual"
	StockTenderOfferFieldShareType       = "share_type"
	StockTenderOfferFieldTodayAccount    = "today_account"
	StockTenderOfferFieldTodayShare      = "today_share"
	StockTenderOfferFieldTodayRatio      = "today_ratio"
	StockTenderOfferFieldWithdrawAccount = "withdraw_account"
	StockTenderOfferFieldWithdrawShare   = "withdraw_share"
	StockTenderOfferFieldNetAccount      = "net_account"
	StockTenderOfferFieldNetShare        = "net_share"
)

// Values accepted by the tender_offer API.
var StockTenderOfferFields = []string{
	StockTenderOfferFieldTSCode,
	StockTenderOfferFieldTradeDate,
	StockTenderOfferFieldExchange,
	StockTenderOfferFieldOfferCode,
	StockTenderOfferFieldBizType,
	StockTenderOfferFieldOfferType,
	StockTenderOfferFieldAcquirer,
	StockTenderOfferFieldStartDate,
	StockTenderOfferFieldEndDate,
	StockTenderOfferFieldResidual,
	StockTenderOfferFieldShareType,
	StockTenderOfferFieldTodayAccount,
	StockTenderOfferFieldTodayShare,
	StockTenderOfferFieldTodayRatio,
	StockTenderOfferFieldWithdrawAccount,
	StockTenderOfferFieldWithdrawShare,
	StockTenderOfferFieldNetAccount,
	StockTenderOfferFieldNetShare,
}

// StockTenderOfferAPIName is the name of the tender_offer API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockTenderOfferAPIName = "tender_offer"

// StockTenderOfferExchanges are the exchanges accepted by the tender_offer API.
var StockTenderOfferExchanges = []Exchange{
	ExchangeSSE,
	ExchangeSZSE,
	ExchangeBSE,
}

// StockTenderOfferParams holds the input parameters of the tender_offer API.
// Every parameter is optional.
type StockTenderOfferParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// Exchange selects the exchange of the stock.
	Exchange Exchange `json:"exchange,omitempty"`
	// TradeDate is the pre-acceptance day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first pre-acceptance day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last pre-acceptance day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockTenderOfferParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("tender_offer: invalid ts_code %q", p.TSCode)
	}
	if p.Exchange != "" && !slices.Contains(StockTenderOfferExchanges, p.Exchange) {
		return fmt.Errorf("tender_offer: invalid exchange %q", p.Exchange)
	}
	if err := validateDate(StockTenderOfferAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(StockTenderOfferAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockTenderOfferAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockTenderOfferFields, field) {
			return fmt.Errorf("tender_offer: unknown field %q", field)
		}
	}

	return nil
}

// StockTenderOfferItem is one row of the tender_offer response.
type StockTenderOfferItem struct {
	TSCode          string   `json:"ts_code"`
	TradeDate       string   `json:"trade_date"`
	Exchange        Exchange `json:"exchange"`
	OfferCode       string   `json:"offer_code"`
	BizType         string   `json:"biz_type"`
	OfferType       string   `json:"offer_type"`
	Acquirer        string   `json:"acquirer"`
	StartDate       string   `json:"start_date"`
	EndDate         string   `json:"end_date"`
	Residual        string   `json:"residual"`
	ShareType       string   `json:"share_type"`
	TodayAccount    int      `json:"today_account"`
	TodayShare      float64  `json:"today_share"`
	TodayRatio      float64  `json:"today_ratio"`
	WithdrawAccount int      `json:"withdraw_account"`
	WithdrawShare   float64  `json:"withdraw_share"`
	NetAccount      int      `json:"net_account"`
	NetShare        float64  `json:"net_share"`
}

// StockTenderOfferList is a list of tender_offer rows.
type StockTenderOfferList []*StockTenderOfferItem

// TenderOffer returns the tender offers, the residual share purchases and the
// tender repurchases disclosed by the exchanges. The parameters select the
// stocks, the exchanges and the pre-acceptance days to fetch, every parameter is
// optional.
//
// API: tender_offer, see https://tushare.pro/document/2?doc_id=560.
// The API requires 6000 points, is updated at 18:00 on the trading days and
// returns at most 3000 rows per request. It documents no limit and offset, so the
// request is not paginated, and no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) TenderOffer(ctx context.Context, params *StockTenderOfferParams, opts ...*RequestOption) (StockTenderOfferList, error) {
	if params == nil {
		params = &StockTenderOfferParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockTenderOfferAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockTenderOfferList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
