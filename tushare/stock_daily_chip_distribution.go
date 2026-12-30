package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the cyq_chips response.
const (
	StockDailyChipDistributionFieldTSCode    = "ts_code"
	StockDailyChipDistributionFieldTradeDate = "trade_date"
	StockDailyChipDistributionFieldPrice     = "price"
	StockDailyChipDistributionFieldPercent   = "percent"
)

// Values accepted by the cyq_chips API.
var StockDailyChipDistributionFields = []string{
	StockDailyChipDistributionFieldTSCode,
	StockDailyChipDistributionFieldTradeDate,
	StockDailyChipDistributionFieldPrice,
	StockDailyChipDistributionFieldPercent,
}

// StockDailyChipDistributionAPIName is the name of the cyq_chips API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockDailyChipDistributionAPIName = "cyq_chips"

// StockDailyChipDistributionParams holds the input parameters of the cyq_chips API.
// TSCode is required.
type StockDailyChipDistributionParams struct {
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
func (p *StockDailyChipDistributionParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("cyq_chips: ts_code is required")
	}
	if !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("cyq_chips: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(StockDailyChipDistributionAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(StockDailyChipDistributionAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockDailyChipDistributionAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockDailyChipDistributionFields, field) {
			return fmt.Errorf("cyq_chips: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyChipDistributionItem is one row of the cyq_chips response.
type StockDailyChipDistributionItem struct {
	TSCode    string  `json:"ts_code"`
	TradeDate string  `json:"trade_date"`
	Price     float64 `json:"price"`
	Percent   float64 `json:"percent"`
}

// StockDailyChipDistributionList is a list of cyq_chips rows.
type StockDailyChipDistributionList []*StockDailyChipDistributionItem

// DailyChipDistribution returns the distribution of the chips of the A
// shares, the share of every price level, the data starts in 2018 and is
// updated between 18:00 and 19:00 every day.
//
// API: cyq_chips, see https://tushare.pro/document/2?doc_id=294.
// The API requires 5000 points, which allows 20000 requests per day and 200
// requests per minute, declared in apiRateLimits, 10000 points allow 200000
// requests per day and 15000 points remove the limit on the total, WithPoints
// selects the tier of the account. It returns at most 6000 rows per request.
// It documents no limit and offset, so the request is not paginated.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyChipDistribution(ctx context.Context, params *StockDailyChipDistributionParams, opts ...*RequestOption) (StockDailyChipDistributionList, error) {
	if params == nil {
		params = &StockDailyChipDistributionParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockDailyChipDistributionAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyChipDistributionList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
