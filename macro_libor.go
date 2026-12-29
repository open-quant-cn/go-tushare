package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the libor response.
const (
	LIBORFieldDate        = "date"
	LIBORFieldCurrType    = "curr_type"
	LIBORFieldOvernight   = "on"
	LIBORFieldOneWeek     = "1w"
	LIBORFieldOneMonth    = "1m"
	LIBORFieldTwoMonth    = "2m"
	LIBORFieldThreeMonth  = "3m"
	LIBORFieldSixMonth    = "6m"
	LIBORFieldTwelveMonth = "12m"
)

// Values accepted by the libor API.
var liborFields = []string{
	LIBORFieldDate,
	LIBORFieldCurrType,
	LIBORFieldOvernight,
	LIBORFieldOneWeek,
	LIBORFieldOneMonth,
	LIBORFieldTwoMonth,
	LIBORFieldThreeMonth,
	LIBORFieldSixMonth,
	LIBORFieldTwelveMonth,
}

// liborAPIName is the name of the libor API, it also keys the
// rate limit declared by the API in apiRateLimits.
const liborAPIName = "libor"

// LIBORCurrType is the currency of the Libor rates.
type LIBORCurrType string

// Values accepted by LIBORCurrType.
const (
	LIBORCurrTypeUSD LIBORCurrType = "USD"
	LIBORCurrTypeEUR LIBORCurrType = "EUR"
	LIBORCurrTypeJPY LIBORCurrType = "JPY"
	LIBORCurrTypeGBP LIBORCurrType = "GBP"
	LIBORCurrTypeCHF LIBORCurrType = "CHF"
)

// liborCurrTypes are the currencies accepted by the libor API.
var liborCurrTypes = []LIBORCurrType{
	LIBORCurrTypeUSD,
	LIBORCurrTypeEUR,
	LIBORCurrTypeJPY,
	LIBORCurrTypeGBP,
	LIBORCurrTypeCHF,
}

// LIBORParams holds the input parameters of the libor API.
// Every parameter is optional.
type LIBORParams struct {
	// Date is the day of the rates, formatted as YYYYMMDD.
	Date string `json:"date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// CurrType selects the currency of the rates, it defaults to LIBORCurrTypeUSD.
	CurrType LIBORCurrType `json:"curr_type,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *LIBORParams) validate() error {
	if err := validateDate(liborAPIName, "date", p.Date); err != nil {
		return err
	}
	if err := validateDate(liborAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(liborAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if p.CurrType != "" && !slices.Contains(liborCurrTypes, p.CurrType) {
		return fmt.Errorf("libor: invalid curr_type %q", p.CurrType)
	}
	for _, field := range p.Fields {
		if !slices.Contains(liborFields, field) {
			return fmt.Errorf("libor: unknown field %q", field)
		}
	}

	return nil
}

// LIBORItem is one row of the libor response.
type LIBORItem struct {
	Date        string  `json:"date"`
	CurrType    string  `json:"curr_type"`
	Overnight   float64 `json:"on"`
	OneWeek     float64 `json:"1w"`
	OneMonth    float64 `json:"1m"`
	TwoMonth    float64 `json:"2m"`
	ThreeMonth  float64 `json:"3m"`
	SixMonth    float64 `json:"6m"`
	TwelveMonth float64 `json:"12m"`
}

// LIBORList is a list of libor rows.
type LIBORList []*LIBORItem

// LIBOR returns the London Interbank Offered Rate of every term.
//
// API: libor, see https://tushare.pro/document/2?doc_id=152.
// The API requires 120 points and returns at most 4000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) LIBOR(ctx context.Context, params *LIBORParams, opts ...*RequestOption) (LIBORList, error) {
	if params == nil {
		params = &LIBORParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: liborAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(LIBORList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
