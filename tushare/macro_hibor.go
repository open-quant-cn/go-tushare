package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the hibor response.
const (
	HIBORFieldDate        = "date"
	HIBORFieldOvernight   = "on"
	HIBORFieldOneWeek     = "1w"
	HIBORFieldTwoWeek     = "2w"
	HIBORFieldOneMonth    = "1m"
	HIBORFieldTwoMonth    = "2m"
	HIBORFieldThreeMonth  = "3m"
	HIBORFieldSixMonth    = "6m"
	HIBORFieldTwelveMonth = "12m"
)

// Values accepted by the hibor API.
var hiborFields = []string{
	HIBORFieldDate,
	HIBORFieldOvernight,
	HIBORFieldOneWeek,
	HIBORFieldTwoWeek,
	HIBORFieldOneMonth,
	HIBORFieldTwoMonth,
	HIBORFieldThreeMonth,
	HIBORFieldSixMonth,
	HIBORFieldTwelveMonth,
}

// hiborAPIName is the name of the hibor API, it also keys the
// rate limit declared by the API in apiRateLimits.
const hiborAPIName = "hibor"

// HIBORParams holds the input parameters of the hibor API.
// Every parameter is optional.
type HIBORParams struct {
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
func (p *HIBORParams) validate() error {
	if err := validateDate(hiborAPIName, "date", p.Date); err != nil {
		return err
	}
	if err := validateDate(hiborAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(hiborAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(hiborFields, field) {
			return fmt.Errorf("hibor: unknown field %q", field)
		}
	}

	return nil
}

// HIBORItem is one row of the hibor response.
type HIBORItem struct {
	Date        string  `json:"date"`
	Overnight   float64 `json:"on"`
	OneWeek     float64 `json:"1w"`
	TwoWeek     float64 `json:"2w"`
	OneMonth    float64 `json:"1m"`
	TwoMonth    float64 `json:"2m"`
	ThreeMonth  float64 `json:"3m"`
	SixMonth    float64 `json:"6m"`
	TwelveMonth float64 `json:"12m"`
}

// HIBORList is a list of hibor rows.
type HIBORList []*HIBORItem

// HIBOR returns the Hong Kong Interbank Offered Rate of every term.
//
// API: hibor, see https://tushare.pro/document/2?doc_id=153.
// The API requires 120 points and returns at most 4000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) HIBOR(ctx context.Context, params *HIBORParams, opts ...*RequestOption) (HIBORList, error) {
	if params == nil {
		params = &HIBORParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: hiborAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(HIBORList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
