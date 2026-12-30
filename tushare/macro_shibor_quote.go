package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the shibor_quote response.
const (
	SHIBORQuoteFieldDate          = "date"
	SHIBORQuoteFieldBank          = "bank"
	SHIBORQuoteFieldOvernightBid  = "on_b"
	SHIBORQuoteFieldOvernightAsk  = "on_a"
	SHIBORQuoteFieldOneWeekBid    = "1w_b"
	SHIBORQuoteFieldOneWeekAsk    = "1w_a"
	SHIBORQuoteFieldTwoWeekBid    = "2w_b"
	SHIBORQuoteFieldTwoWeekAsk    = "2w_a"
	SHIBORQuoteFieldOneMonthBid   = "1m_b"
	SHIBORQuoteFieldOneMonthAsk   = "1m_a"
	SHIBORQuoteFieldThreeMonthBid = "3m_b"
	SHIBORQuoteFieldThreeMonthAsk = "3m_a"
	SHIBORQuoteFieldSixMonthBid   = "6m_b"
	SHIBORQuoteFieldSixMonthAsk   = "6m_a"
	SHIBORQuoteFieldNineMonthBid  = "9m_b"
	SHIBORQuoteFieldNineMonthAsk  = "9m_a"
	SHIBORQuoteFieldOneYearBid    = "1y_b"
	SHIBORQuoteFieldOneYearAsk    = "1y_a"
)

// Values accepted by the shibor_quote API.
var ShiborQuoteFields = []string{
	SHIBORQuoteFieldDate,
	SHIBORQuoteFieldBank,
	SHIBORQuoteFieldOvernightBid,
	SHIBORQuoteFieldOvernightAsk,
	SHIBORQuoteFieldOneWeekBid,
	SHIBORQuoteFieldOneWeekAsk,
	SHIBORQuoteFieldTwoWeekBid,
	SHIBORQuoteFieldTwoWeekAsk,
	SHIBORQuoteFieldOneMonthBid,
	SHIBORQuoteFieldOneMonthAsk,
	SHIBORQuoteFieldThreeMonthBid,
	SHIBORQuoteFieldThreeMonthAsk,
	SHIBORQuoteFieldSixMonthBid,
	SHIBORQuoteFieldSixMonthAsk,
	SHIBORQuoteFieldNineMonthBid,
	SHIBORQuoteFieldNineMonthAsk,
	SHIBORQuoteFieldOneYearBid,
	SHIBORQuoteFieldOneYearAsk,
}

// ShiborQuoteAPIName is the name of the shibor_quote API, it also keys the
// rate limit declared by the API in apiRateLimits.
const ShiborQuoteAPIName = "shibor_quote"

// SHIBORQuoteParams holds the input parameters of the shibor_quote API.
// Every parameter is optional.
type SHIBORQuoteParams struct {
	// Date is the day of the quotes, formatted as YYYYMMDD.
	Date string `json:"date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Bank is the name of the bank that quotes the rates.
	Bank string `json:"bank,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *SHIBORQuoteParams) validate() error {
	if err := validateDate(ShiborQuoteAPIName, "date", p.Date); err != nil {
		return err
	}
	if err := validateDate(ShiborQuoteAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(ShiborQuoteAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(ShiborQuoteFields, field) {
			return fmt.Errorf("shibor_quote: unknown field %q", field)
		}
	}

	return nil
}

// SHIBORQuoteItem is one row of the shibor_quote response.
type SHIBORQuoteItem struct {
	Date          string  `json:"date"`
	Bank          string  `json:"bank"`
	OvernightBid  float64 `json:"on_b"`
	OvernightAsk  float64 `json:"on_a"`
	OneWeekBid    float64 `json:"1w_b"`
	OneWeekAsk    float64 `json:"1w_a"`
	TwoWeekBid    float64 `json:"2w_b"`
	TwoWeekAsk    float64 `json:"2w_a"`
	OneMonthBid   float64 `json:"1m_b"`
	OneMonthAsk   float64 `json:"1m_a"`
	ThreeMonthBid float64 `json:"3m_b"`
	ThreeMonthAsk float64 `json:"3m_a"`
	SixMonthBid   float64 `json:"6m_b"`
	SixMonthAsk   float64 `json:"6m_a"`
	NineMonthBid  float64 `json:"9m_b"`
	NineMonthAsk  float64 `json:"9m_a"`
	OneYearBid    float64 `json:"1y_b"`
	OneYearAsk    float64 `json:"1y_a"`
}

// SHIBORQuoteList is a list of shibor_quote rows.
type SHIBORQuoteList []*SHIBORQuoteItem

// SHIBORQuote returns the bid and ask quotes of the banks that quote the
// Shanghai Interbank Offered Rate.
//
// API: shibor_quote, see https://tushare.pro/document/2?doc_id=150.
// The API requires 120 points and returns at most 4000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) SHIBORQuote(ctx context.Context, params *SHIBORQuoteParams, opts ...*RequestOption) (SHIBORQuoteList, error) {
	if params == nil {
		params = &SHIBORQuoteParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: ShiborQuoteAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(SHIBORQuoteList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
