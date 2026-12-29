package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the shibor_lpr response.
const (
	CNLPRFieldDate     = "date"
	CNLPRFieldOneYear  = "1y"
	CNLPRFieldFiveYear = "5y"
)

// Values accepted by the shibor_lpr API.
var cnlprFields = []string{
	CNLPRFieldDate,
	CNLPRFieldOneYear,
	CNLPRFieldFiveYear,
}

// cnlprAPIName is the name of the shibor_lpr API, it also keys the
// rate limit declared by the API in apiRateLimits.
const cnlprAPIName = "shibor_lpr"

// CNLPRParams holds the input parameters of the shibor_lpr API.
// Every parameter is optional.
type CNLPRParams struct {
	// Date is the day of the data, formatted as YYYYMMDD.
	Date string `json:"date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *CNLPRParams) validate() error {
	if err := validateDate(cnlprAPIName, "date", p.Date); err != nil {
		return err
	}
	if err := validateDate(cnlprAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(cnlprAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(cnlprFields, field) {
			return fmt.Errorf("shibor_lpr: unknown field %q", field)
		}
	}

	return nil
}

// CNLPRItem is one row of the shibor_lpr response.
type CNLPRItem struct {
	Date     string  `json:"date"`
	OneYear  float64 `json:"1y"`
	FiveYear float64 `json:"5y"`
}

// CNLPRList is a list of shibor_lpr rows.
type CNLPRList []*CNLPRItem

// CNLPR returns the loan prime rate of China, the data starts on 2013-10-25
// and is updated every month.
//
// API: shibor_lpr, see https://tushare.pro/document/2?doc_id=151.
// The API requires 120 points, the formal access requires 5000 points and
// allows 500 requests per minute, the base points document no requests per
// minute, so the request falls back to the base rate limit of the client. It
// returns at most 4000 rows per request and documents no limit and offset, so
// the request is not paginated.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) CNLPR(ctx context.Context, params *CNLPRParams, opts ...*RequestOption) (CNLPRList, error) {
	if params == nil {
		params = &CNLPRParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: cnlprAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(CNLPRList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
