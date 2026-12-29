package tushare

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Fields of the fut_weekly_detail response.
const (
	FuturesWeeklyTradingReportFieldExchange     = "exchange"
	FuturesWeeklyTradingReportFieldPrd          = "prd"
	FuturesWeeklyTradingReportFieldName         = "name"
	FuturesWeeklyTradingReportFieldVol          = "vol"
	FuturesWeeklyTradingReportFieldVolYoy       = "vol_yoy"
	FuturesWeeklyTradingReportFieldAmount       = "amount"
	FuturesWeeklyTradingReportFieldAmountYoy    = "amout_yoy"
	FuturesWeeklyTradingReportFieldCumVol       = "cumvol"
	FuturesWeeklyTradingReportFieldCumVolYoy    = "cumvol_yoy"
	FuturesWeeklyTradingReportFieldCumAmt       = "cumamt"
	FuturesWeeklyTradingReportFieldCumAmtYoy    = "cumamt_yoy"
	FuturesWeeklyTradingReportFieldOpenInterest = "open_interest"
	FuturesWeeklyTradingReportFieldInterestWow  = "interest_wow"
	FuturesWeeklyTradingReportFieldMcClose      = "mc_close"
	FuturesWeeklyTradingReportFieldCloseWow     = "close_wow"
	FuturesWeeklyTradingReportFieldWeek         = "week"
	FuturesWeeklyTradingReportFieldWeekDate     = "week_date"
)

// Values accepted by the fut_weekly_detail API.
var (
	futuresWeeklyTradingReportExchanges = []Exchange{ExchangeCFFEX, ExchangeDCE, ExchangeCZCE, ExchangeSHFE, ExchangeINE, ExchangeGFEX}
	futuresWeeklyTradingReportFields    = []string{
		FuturesWeeklyTradingReportFieldExchange,
		FuturesWeeklyTradingReportFieldPrd,
		FuturesWeeklyTradingReportFieldName,
		FuturesWeeklyTradingReportFieldVol,
		FuturesWeeklyTradingReportFieldVolYoy,
		FuturesWeeklyTradingReportFieldAmount,
		FuturesWeeklyTradingReportFieldAmountYoy,
		FuturesWeeklyTradingReportFieldCumVol,
		FuturesWeeklyTradingReportFieldCumVolYoy,
		FuturesWeeklyTradingReportFieldCumAmt,
		FuturesWeeklyTradingReportFieldCumAmtYoy,
		FuturesWeeklyTradingReportFieldOpenInterest,
		FuturesWeeklyTradingReportFieldInterestWow,
		FuturesWeeklyTradingReportFieldMcClose,
		FuturesWeeklyTradingReportFieldCloseWow,
		FuturesWeeklyTradingReportFieldWeek,
		FuturesWeeklyTradingReportFieldWeekDate,
	}
)

// futuresWeeklyTradingReportAPIName is the name of the fut_weekly_detail API, it also keys the
// rate limit declared by the API in apiRateLimits.
const futuresWeeklyTradingReportAPIName = "fut_weekly_detail"

// futuresWeeklyTradingReportWeekPattern matches a week parameter of the
// fut_weekly_detail API, formatted as YYYYWW.
var futuresWeeklyTradingReportWeekPattern = regexp.MustCompile(`^\d{6}$`)

// validateFuturesWeeklyTradingReportWeek checks that a week parameter of the
// fut_weekly_detail API is empty or a week of a year formatted as YYYYWW.
func validateFuturesWeeklyTradingReportWeek(name, value string) error {
	if value == "" {
		return nil
	}
	if !futuresWeeklyTradingReportWeekPattern.MatchString(value) {
		return fmt.Errorf("fut_weekly_detail: invalid %s %q, expected YYYYWW", name, value)
	}
	// The pattern guarantees that the last two characters are digits.
	week, _ := strconv.Atoi(value[4:])
	if week < 1 || week > 53 {
		return fmt.Errorf("fut_weekly_detail: invalid %s %q, expected YYYYWW", name, value)
	}

	return nil
}

// FuturesWeeklyTradingReportParams holds the input parameters of the
// fut_weekly_detail API. Every parameter is optional.
type FuturesWeeklyTradingReportParams struct {
	// Week is the week of the report, formatted as YYYYWW, for example 202001 is
	// the first week of 2020.
	Week string `json:"week,omitempty"`
	// Prd is the code of the futures products, several codes are separated by
	// commas.
	Prd string `json:"prd,omitempty"`
	// StartWeek is the first week of the range, formatted as YYYYWW.
	StartWeek string `json:"start_week,omitempty"`
	// EndWeek is the last week of the range, formatted as YYYYWW.
	EndWeek string `json:"end_week,omitempty"`
	// Exchange is the exchange code of the products.
	Exchange Exchange `json:"exchange,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FuturesWeeklyTradingReportParams) validate() error {
	if err := validateFuturesWeeklyTradingReportWeek("week", p.Week); err != nil {
		return err
	}
	if err := validateFuturesWeeklyTradingReportWeek("start_week", p.StartWeek); err != nil {
		return err
	}
	if err := validateFuturesWeeklyTradingReportWeek("end_week", p.EndWeek); err != nil {
		return err
	}
	if p.Exchange != "" && !slices.Contains(futuresWeeklyTradingReportExchanges, p.Exchange) {
		return fmt.Errorf("fut_weekly_detail: invalid exchange %q", p.Exchange)
	}
	for _, field := range p.Fields {
		if !slices.Contains(futuresWeeklyTradingReportFields, field) {
			return fmt.Errorf("fut_weekly_detail: unknown field %q", field)
		}
	}

	return nil
}

// FuturesWeeklyTradingReportItem is one row of the fut_weekly_detail response.
type FuturesWeeklyTradingReportItem struct {
	Exchange     Exchange `json:"exchange"`
	Prd          string   `json:"prd"`
	Name         string   `json:"name"`
	Vol          int      `json:"vol"`
	VolYoy       float64  `json:"vol_yoy"`
	Amount       float64  `json:"amount"`
	AmountYoy    float64  `json:"amout_yoy"`
	CumVol       int      `json:"cumvol"`
	CumVolYoy    float64  `json:"cumvol_yoy"`
	CumAmt       float64  `json:"cumamt"`
	CumAmtYoy    float64  `json:"cumamt_yoy"`
	OpenInterest int      `json:"open_interest"`
	InterestWow  float64  `json:"interest_wow"`
	McClose      float64  `json:"mc_close"`
	CloseWow     float64  `json:"close_wow"`
	Week         string   `json:"week"`
	WeekDate     string   `json:"week_date"`
}

// FuturesWeeklyTradingReportList is a list of fut_weekly_detail rows.
type FuturesWeeklyTradingReportList []*FuturesWeeklyTradingReportItem

// FuturesWeeklyTradingReport returns the weekly trading statistics of the
// main futures products, the data starts in March 2010.
//
// API: fut_weekly_detail, see https://tushare.pro/document/2?doc_id=216.
// The API requires 600 points and returns at most 4000 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The API documents no requests per minute, it only states that a higher
// points tier allows a higher frequency.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FuturesAPI) FuturesWeeklyTradingReport(ctx context.Context, params *FuturesWeeklyTradingReportParams, opts ...*RequestOption) (FuturesWeeklyTradingReportList, error) {
	if params == nil {
		params = &FuturesWeeklyTradingReportParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: futuresWeeklyTradingReportAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FuturesWeeklyTradingReportList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
