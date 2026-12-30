package tushare

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Fields of the stk_ah_comparison response.
const (
	StockAHSharePriceRatioFieldHKCode       = "hk_code"
	StockAHSharePriceRatioFieldTSCode       = "ts_code"
	StockAHSharePriceRatioFieldTradeDate    = "trade_date"
	StockAHSharePriceRatioFieldHKName       = "hk_name"
	StockAHSharePriceRatioFieldHKPctChg     = "hk_pct_chg"
	StockAHSharePriceRatioFieldHKClose      = "hk_close"
	StockAHSharePriceRatioFieldName         = "name"
	StockAHSharePriceRatioFieldClose        = "close"
	StockAHSharePriceRatioFieldPctChg       = "pct_chg"
	StockAHSharePriceRatioFieldAHComparison = "ah_comparison"
	StockAHSharePriceRatioFieldAHPremium    = "ah_premium"
)

// Values accepted by the stk_ah_comparison API.
var StockAHSharePriceRatioFields = []string{
	StockAHSharePriceRatioFieldHKCode,
	StockAHSharePriceRatioFieldTSCode,
	StockAHSharePriceRatioFieldTradeDate,
	StockAHSharePriceRatioFieldHKName,
	StockAHSharePriceRatioFieldHKPctChg,
	StockAHSharePriceRatioFieldHKClose,
	StockAHSharePriceRatioFieldName,
	StockAHSharePriceRatioFieldClose,
	StockAHSharePriceRatioFieldPctChg,
	StockAHSharePriceRatioFieldAHComparison,
	StockAHSharePriceRatioFieldAHPremium,
}

// StockAHSharePriceRatioAPIName is the name of the stk_ah_comparison API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockAHSharePriceRatioAPIName = "stk_ah_comparison"

// stockAHSharePriceRatioHKCodePattern matches one Hong Kong stock code,
// five digits followed by the .HK suffix, or several codes separated by
// commas.
var stockAHSharePriceRatioHKCodePattern = regexp.MustCompile(`^\d{5}\.HK(,\d{5}\.HK)*$`)

// StockAHSharePriceRatioParams holds the input parameters of the stk_ah_comparison API.
// Every parameter is optional.
type StockAHSharePriceRatioParams struct {
	// HKCode is the Hong Kong stock code, a single code or several codes separated by commas.
	HKCode string `json:"hk_code,omitempty"`
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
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
func (p *StockAHSharePriceRatioParams) validate() error {
	if p.HKCode != "" && !stockAHSharePriceRatioHKCodePattern.MatchString(p.HKCode) {
		return fmt.Errorf("stk_ah_comparison: invalid hk_code %q", p.HKCode)
	}
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("stk_ah_comparison: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(StockAHSharePriceRatioAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(StockAHSharePriceRatioAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockAHSharePriceRatioAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockAHSharePriceRatioFields, field) {
			return fmt.Errorf("stk_ah_comparison: unknown field %q", field)
		}
	}

	return nil
}

// StockAHSharePriceRatioItem is one row of the stk_ah_comparison response.
type StockAHSharePriceRatioItem struct {
	HKCode       string  `json:"hk_code"`
	TSCode       string  `json:"ts_code"`
	TradeDate    string  `json:"trade_date"`
	HKName       string  `json:"hk_name"`
	HKPctChg     float64 `json:"hk_pct_chg"`
	HKClose      float64 `json:"hk_close"`
	Name         string  `json:"name"`
	Close        float64 `json:"close"`
	PctChg       float64 `json:"pct_chg"`
	AHComparison float64 `json:"ah_comparison"`
	AHPremium    float64 `json:"ah_premium"`
}

// StockAHSharePriceRatioList is a list of stk_ah_comparison rows.
type StockAHSharePriceRatioList []*StockAHSharePriceRatioItem

// AHSharePriceRatio returns the price ratio of the A shares and the H shares
// of the same company, the data starts on 20250812 and is updated at 17:00
// after the market closes.
//
// API: stk_ah_comparison, see https://tushare.pro/document/2?doc_id=399.
// The API requires 5000 points and returns at most 1000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) AHSharePriceRatio(ctx context.Context, params *StockAHSharePriceRatioParams, opts ...*RequestOption) (StockAHSharePriceRatioList, error) {
	if params == nil {
		params = &StockAHSharePriceRatioParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockAHSharePriceRatioAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockAHSharePriceRatioList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
