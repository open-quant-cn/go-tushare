package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the us_hs response.
const (
	USHousingStartsFieldTradeDate = "trade_date"
	USHousingStartsFieldCategory  = "category"
	USHousingStartsFieldUnit      = "unit"
	USHousingStartsFieldValue     = "value"
)

// Values accepted by the us_hs API.
var usHousingStartsFields = []string{
	USHousingStartsFieldTradeDate,
	USHousingStartsFieldCategory,
	USHousingStartsFieldUnit,
	USHousingStartsFieldValue,
}

// usHousingStartsAPIName is the name of the us_hs API, it also keys the
// rate limit declared by the API in apiRateLimits.
const usHousingStartsAPIName = "us_hs"

// USHousingStartsParams holds the input parameters of the us_hs API.
// Every parameter is optional.
type USHousingStartsParams struct {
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
func (p *USHousingStartsParams) validate() error {
	if err := validateDate(usHousingStartsAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(usHousingStartsAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(usHousingStartsAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(usHousingStartsFields, field) {
			return fmt.Errorf("us_hs: unknown field %q", field)
		}
	}

	return nil
}

// USHousingStartsItem is one row of the us_hs response.
type USHousingStartsItem struct {
	TradeDate string  `json:"trade_date"`
	Category  string  `json:"category"`
	Unit      string  `json:"unit"`
	Value     float64 `json:"value"`
}

// USHousingStartsList is a list of us_hs rows.
type USHousingStartsList []*USHousingStartsItem

// USHousingStarts returns the number of the housing starts of the United States.
//
// API: us_hs, see https://tushare.pro/document/2?doc_id=528.
// The API requires 5000 points and returns at most 300 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) USHousingStarts(ctx context.Context, params *USHousingStartsParams, opts ...*RequestOption) (USHousingStartsList, error) {
	if params == nil {
		params = &USHousingStartsParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: usHousingStartsAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(USHousingStartsList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
