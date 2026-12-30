package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the eco_cal response.
const (
	GlobalEconomicEventFieldDate      = "date"
	GlobalEconomicEventFieldTime      = "time"
	GlobalEconomicEventFieldCurrency  = "currency"
	GlobalEconomicEventFieldCountry   = "country"
	GlobalEconomicEventFieldEvent     = "event"
	GlobalEconomicEventFieldValue     = "value"
	GlobalEconomicEventFieldPreValue  = "pre_value"
	GlobalEconomicEventFieldForeValue = "fore_value"
)

// Values accepted by the eco_cal API.
var GlobalEconomicEventFields = []string{
	GlobalEconomicEventFieldDate,
	GlobalEconomicEventFieldTime,
	GlobalEconomicEventFieldCurrency,
	GlobalEconomicEventFieldCountry,
	GlobalEconomicEventFieldEvent,
	GlobalEconomicEventFieldValue,
	GlobalEconomicEventFieldPreValue,
	GlobalEconomicEventFieldForeValue,
}

// GlobalEconomicEventAPIName is the name of the eco_cal API, it also keys the
// rate limit declared by the API in apiRateLimits.
const GlobalEconomicEventAPIName = "eco_cal"

// GlobalEconomicEventParams holds the input parameters of the eco_cal API.
// Every parameter is optional.
type GlobalEconomicEventParams struct {
	// Date is the day of the events, formatted as YYYYMMDD.
	Date string `json:"date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Currency is the currency code of the events, the API does not document the accepted values, so it is sent as is.
	Currency string `json:"currency,omitempty"`
	// Country is the country of the events, for example 中国 or 美国.
	Country string `json:"country,omitempty"`
	// Event is the name of the events, the API matches it loosely, for example *非农*.
	Event string `json:"event,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *GlobalEconomicEventParams) validate() error {
	if err := validateDate(GlobalEconomicEventAPIName, "date", p.Date); err != nil {
		return err
	}
	if err := validateDate(GlobalEconomicEventAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(GlobalEconomicEventAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(GlobalEconomicEventFields, field) {
			return fmt.Errorf("eco_cal: unknown field %q", field)
		}
	}

	return nil
}

// GlobalEconomicEventItem is one row of the eco_cal response.
type GlobalEconomicEventItem struct {
	Date      string `json:"date"`
	Time      string `json:"time"`
	Currency  string `json:"currency"`
	Country   string `json:"country"`
	Event     string `json:"event"`
	Value     string `json:"value"`
	PreValue  string `json:"pre_value"`
	ForeValue string `json:"fore_value"`
}

// GlobalEconomicEventList is a list of eco_cal rows.
type GlobalEconomicEventList []*GlobalEconomicEventItem

// GlobalEconomicEvent returns the global economic calendar and the values of
// the events.
//
// API: eco_cal, see https://tushare.pro/document/2?doc_id=233.
// The API requires 2000 points and returns at most 100 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) GlobalEconomicEvent(ctx context.Context, params *GlobalEconomicEventParams, opts ...*RequestOption) (GlobalEconomicEventList, error) {
	if params == nil {
		params = &GlobalEconomicEventParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: GlobalEconomicEventAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(GlobalEconomicEventList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
