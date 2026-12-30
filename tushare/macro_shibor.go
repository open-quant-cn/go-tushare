package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the shibor response.
const (
	SHIBORFieldDate       = "date"
	SHIBORFieldOvernight  = "on"
	SHIBORFieldOneWeek    = "1w"
	SHIBORFieldTwoWeek    = "2w"
	SHIBORFieldOneMonth   = "1m"
	SHIBORFieldThreeMonth = "3m"
	SHIBORFieldSixMonth   = "6m"
	SHIBORFieldNineMonth  = "9m"
	SHIBORFieldOneYear    = "1y"
)

// Values accepted by the shibor API.
var ShiborFields = []string{
	SHIBORFieldDate,
	SHIBORFieldOvernight,
	SHIBORFieldOneWeek,
	SHIBORFieldTwoWeek,
	SHIBORFieldOneMonth,
	SHIBORFieldThreeMonth,
	SHIBORFieldSixMonth,
	SHIBORFieldNineMonth,
	SHIBORFieldOneYear,
}

// ShiborAPIName is the name of the shibor API, it also keys the
// rate limit declared by the API in apiRateLimits.
const ShiborAPIName = "shibor"

// SHIBORParams holds the input parameters of the shibor API.
// Every parameter is optional.
type SHIBORParams struct {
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
func (p *SHIBORParams) validate() error {
	if err := validateDate(ShiborAPIName, "date", p.Date); err != nil {
		return err
	}
	if err := validateDate(ShiborAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(ShiborAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(ShiborFields, field) {
			return fmt.Errorf("shibor: unknown field %q", field)
		}
	}

	return nil
}

// SHIBORItem is one row of the shibor response.
type SHIBORItem struct {
	Date       string  `json:"date"`
	Overnight  float64 `json:"on"`
	OneWeek    float64 `json:"1w"`
	TwoWeek    float64 `json:"2w"`
	OneMonth   float64 `json:"1m"`
	ThreeMonth float64 `json:"3m"`
	SixMonth   float64 `json:"6m"`
	NineMonth  float64 `json:"9m"`
	OneYear    float64 `json:"1y"`
}

// SHIBORList is a list of shibor rows.
type SHIBORList []*SHIBORItem

// SHIBOR returns the Shanghai Interbank Offered Rate of every term.
//
// API: shibor, see https://tushare.pro/document/2?doc_id=149.
// The API requires 120 points and returns at most 2000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) SHIBOR(ctx context.Context, params *SHIBORParams, opts ...*RequestOption) (SHIBORList, error) {
	if params == nil {
		params = &SHIBORParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: ShiborAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(SHIBORList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
