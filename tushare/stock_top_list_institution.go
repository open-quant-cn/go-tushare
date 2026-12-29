package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the top_inst response.
const (
	StockTopListInstitutionFieldTradeDate = "trade_date"
	StockTopListInstitutionFieldTSCode    = "ts_code"
	StockTopListInstitutionFieldExalter   = "exalter"
	StockTopListInstitutionFieldSide      = "side"
	StockTopListInstitutionFieldBuy       = "buy"
	StockTopListInstitutionFieldBuyRate   = "buy_rate"
	StockTopListInstitutionFieldSell      = "sell"
	StockTopListInstitutionFieldSellRate  = "sell_rate"
	StockTopListInstitutionFieldNetBuy    = "net_buy"
	StockTopListInstitutionFieldReason    = "reason"
)

// Values accepted by the top_inst API.
var stockTopListInstitutionFields = []string{
	StockTopListInstitutionFieldTradeDate,
	StockTopListInstitutionFieldTSCode,
	StockTopListInstitutionFieldExalter,
	StockTopListInstitutionFieldSide,
	StockTopListInstitutionFieldBuy,
	StockTopListInstitutionFieldBuyRate,
	StockTopListInstitutionFieldSell,
	StockTopListInstitutionFieldSellRate,
	StockTopListInstitutionFieldNetBuy,
	StockTopListInstitutionFieldReason,
}

// stockTopListInstitutionAPIName is the name of the top_inst API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockTopListInstitutionAPIName = "top_inst"

// StockTopListInstitutionParams holds the input parameters of the top_inst API.
// TradeDate is required.
type StockTopListInstitutionParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD, it is required.
	TradeDate string `json:"trade_date,omitempty"`
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockTopListInstitutionParams) validate() error {
	if p.TradeDate == "" {
		return fmt.Errorf("top_inst: trade_date is required")
	}
	if err := validateDate(stockTopListInstitutionAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("top_inst: invalid ts_code %q", p.TSCode)
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockTopListInstitutionFields, field) {
			return fmt.Errorf("top_inst: unknown field %q", field)
		}
	}

	return nil
}

// StockTopListInstitutionItem is one row of the top_inst response.
type StockTopListInstitutionItem struct {
	TradeDate string  `json:"trade_date"`
	TSCode    string  `json:"ts_code"`
	Exalter   string  `json:"exalter"`
	Side      string  `json:"side"`
	Buy       float64 `json:"buy"`
	BuyRate   float64 `json:"buy_rate"`
	Sell      float64 `json:"sell"`
	SellRate  float64 `json:"sell_rate"`
	NetBuy    float64 `json:"net_buy"`
	Reason    string  `json:"reason"`
}

// StockTopListInstitutionList is a list of top_inst rows.
type StockTopListInstitutionList []*StockTopListInstitutionItem

// TopListInstitution returns the daily trading details of the institutions of
// the dragon and tiger list.
//
// API: top_inst, see https://tushare.pro/document/2?doc_id=107.
// The API requires 5000 points and returns at most 10000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) TopListInstitution(ctx context.Context, params *StockTopListInstitutionParams, opts ...*RequestOption) (StockTopListInstitutionList, error) {
	if params == nil {
		params = &StockTopListInstitutionParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockTopListInstitutionAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockTopListInstitutionList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
