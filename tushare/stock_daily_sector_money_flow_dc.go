package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the moneyflow_ind_dc response.
const (
	StockDailySectorMoneyFlowDCFieldTradeDate        = "trade_date"
	StockDailySectorMoneyFlowDCFieldContentType      = "content_type"
	StockDailySectorMoneyFlowDCFieldTSCode           = "ts_code"
	StockDailySectorMoneyFlowDCFieldName             = "name"
	StockDailySectorMoneyFlowDCFieldPctChange        = "pct_change"
	StockDailySectorMoneyFlowDCFieldClose            = "close"
	StockDailySectorMoneyFlowDCFieldNetAmount        = "net_amount"
	StockDailySectorMoneyFlowDCFieldNetAmountRate    = "net_amount_rate"
	StockDailySectorMoneyFlowDCFieldBuyElgAmount     = "buy_elg_amount"
	StockDailySectorMoneyFlowDCFieldBuyElgAmountRate = "buy_elg_amount_rate"
	StockDailySectorMoneyFlowDCFieldBuyLgAmount      = "buy_lg_amount"
	StockDailySectorMoneyFlowDCFieldBuyLgAmountRate  = "buy_lg_amount_rate"
	StockDailySectorMoneyFlowDCFieldBuyMdAmount      = "buy_md_amount"
	StockDailySectorMoneyFlowDCFieldBuyMdAmountRate  = "buy_md_amount_rate"
	StockDailySectorMoneyFlowDCFieldBuySmAmount      = "buy_sm_amount"
	StockDailySectorMoneyFlowDCFieldBuySmAmountRate  = "buy_sm_amount_rate"
	StockDailySectorMoneyFlowDCFieldBuySmAmountStock = "buy_sm_amount_stock"
	StockDailySectorMoneyFlowDCFieldRank             = "rank"
)

// Values accepted by the moneyflow_ind_dc API.
var StockDailySectorMoneyFlowDCFields = []string{
	StockDailySectorMoneyFlowDCFieldTradeDate,
	StockDailySectorMoneyFlowDCFieldContentType,
	StockDailySectorMoneyFlowDCFieldTSCode,
	StockDailySectorMoneyFlowDCFieldName,
	StockDailySectorMoneyFlowDCFieldPctChange,
	StockDailySectorMoneyFlowDCFieldClose,
	StockDailySectorMoneyFlowDCFieldNetAmount,
	StockDailySectorMoneyFlowDCFieldNetAmountRate,
	StockDailySectorMoneyFlowDCFieldBuyElgAmount,
	StockDailySectorMoneyFlowDCFieldBuyElgAmountRate,
	StockDailySectorMoneyFlowDCFieldBuyLgAmount,
	StockDailySectorMoneyFlowDCFieldBuyLgAmountRate,
	StockDailySectorMoneyFlowDCFieldBuyMdAmount,
	StockDailySectorMoneyFlowDCFieldBuyMdAmountRate,
	StockDailySectorMoneyFlowDCFieldBuySmAmount,
	StockDailySectorMoneyFlowDCFieldBuySmAmountRate,
	StockDailySectorMoneyFlowDCFieldBuySmAmountStock,
	StockDailySectorMoneyFlowDCFieldRank,
}

// StockDailySectorMoneyFlowDCAPIName is the name of the moneyflow_ind_dc API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockDailySectorMoneyFlowDCAPIName = "moneyflow_ind_dc"

// StockDailySectorMoneyFlowDCParams holds the input parameters of the moneyflow_ind_dc API.
// Every parameter is optional.
type StockDailySectorMoneyFlowDCParams struct {
	// TSCode is the code of the board, the API does not document its format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// ContentType selects the type of the money flow, the API documents the industry, the concept and the region types.
	ContentType string `json:"content_type,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockDailySectorMoneyFlowDCParams) validate() error {
	if err := validateDate(StockDailySectorMoneyFlowDCAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(StockDailySectorMoneyFlowDCAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockDailySectorMoneyFlowDCAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockDailySectorMoneyFlowDCFields, field) {
			return fmt.Errorf("moneyflow_ind_dc: unknown field %q", field)
		}
	}

	return nil
}

// StockDailySectorMoneyFlowDCItem is one row of the moneyflow_ind_dc response.
type StockDailySectorMoneyFlowDCItem struct {
	TradeDate        string  `json:"trade_date"`
	ContentType      string  `json:"content_type"`
	TSCode           string  `json:"ts_code"`
	Name             string  `json:"name"`
	PctChange        float64 `json:"pct_change"`
	Close            float64 `json:"close"`
	NetAmount        float64 `json:"net_amount"`
	NetAmountRate    float64 `json:"net_amount_rate"`
	BuyElgAmount     float64 `json:"buy_elg_amount"`
	BuyElgAmountRate float64 `json:"buy_elg_amount_rate"`
	BuyLgAmount      float64 `json:"buy_lg_amount"`
	BuyLgAmountRate  float64 `json:"buy_lg_amount_rate"`
	BuyMdAmount      float64 `json:"buy_md_amount"`
	BuyMdAmountRate  float64 `json:"buy_md_amount_rate"`
	BuySmAmount      float64 `json:"buy_sm_amount"`
	BuySmAmountRate  float64 `json:"buy_sm_amount_rate"`
	BuySmAmountStock string  `json:"buy_sm_amount_stock"`
	Rank             int     `json:"rank"`
}

// StockDailySectorMoneyFlowDCList is a list of moneyflow_ind_dc rows.
type StockDailySectorMoneyFlowDCList []*StockDailySectorMoneyFlowDCItem

// DailySectorMoneyFlowDC returns the daily money flow of the boards published
// by East Money, the data is updated after the market closes.
//
// API: moneyflow_ind_dc, see https://tushare.pro/document/2?doc_id=344.
// The API requires 6000 points and returns at most 5000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailySectorMoneyFlowDC(ctx context.Context, params *StockDailySectorMoneyFlowDCParams, opts ...*RequestOption) (StockDailySectorMoneyFlowDCList, error) {
	if params == nil {
		params = &StockDailySectorMoneyFlowDCParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockDailySectorMoneyFlowDCAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailySectorMoneyFlowDCList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
