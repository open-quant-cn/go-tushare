package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the new_share response.
const (
	NewShareFieldTSCode       = "ts_code"
	NewShareFieldSubCode      = "sub_code"
	NewShareFieldName         = "name"
	NewShareFieldIPODate      = "ipo_date"
	NewShareFieldIssueDate    = "issue_date"
	NewShareFieldAmount       = "amount"
	NewShareFieldMarketAmount = "market_amount"
	NewShareFieldPrice        = "price"
	NewShareFieldPE           = "pe"
	NewShareFieldLimitAmount  = "limit_amount"
	NewShareFieldFunds        = "funds"
	NewShareFieldBallot       = "ballot"
)

// Values accepted by the new_share API.
var NewShareFields = []string{
	NewShareFieldTSCode,
	NewShareFieldSubCode,
	NewShareFieldName,
	NewShareFieldIPODate,
	NewShareFieldIssueDate,
	NewShareFieldAmount,
	NewShareFieldMarketAmount,
	NewShareFieldPrice,
	NewShareFieldPE,
	NewShareFieldLimitAmount,
	NewShareFieldFunds,
	NewShareFieldBallot,
}

// NewShareAPIName is the name of the new_share API, it also keys the rate
// limit declared by the API in apiRateLimits.
const NewShareAPIName = "new_share"

// newSharePageSize is the number of rows of a page, the API returns at most
// 2000 rows per call.
const newSharePageSize = 2000

// NewShareParams holds the input parameters of the new_share API.
type NewShareParams struct {
	// StartDate is the first issue date of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last issue date of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *NewShareParams) validate() error {
	if err := validateDate(NewShareAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(NewShareAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(NewShareFields, field) {
			return fmt.Errorf("new_share: unknown field %q", field)
		}
	}

	return nil
}

// NewShareItem is one row of the new_share response.
type NewShareItem struct {
	TSCode       string  `json:"ts_code"`
	SubCode      string  `json:"sub_code"`
	Name         string  `json:"name"`
	IPODate      string  `json:"ipo_date"`
	IssueDate    string  `json:"issue_date"`
	Amount       float64 `json:"amount"`
	MarketAmount float64 `json:"market_amount"`
	Price        float64 `json:"price"`
	PE           float64 `json:"pe"`
	LimitAmount  float64 `json:"limit_amount"`
	Funds        float64 `json:"funds"`
	Ballot       float64 `json:"ballot"`
}

// NewShareList is a list of new_share rows.
type NewShareList []*NewShareItem

// newShareRequestParams are the params of a new_share page.
type newShareRequestParams struct {
	*NewShareParams
	page
}

// NewShare returns the list of the IPOs, including the issue date, the
// listing date, the amount issued and the issue price.
//
// API: new_share, see https://tushare.pro/document/2?doc_id=123.
// The API requires 120 points and returns at most 2000 rows per call with no
// limit on the total, the range can be narrowed with start_date and end_date.
// The request is paginated with 2000 rows per page, and it documents no
// frequency limit, so every page falls back to the base rate limit of the
// client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) NewShare(ctx context.Context, params *NewShareParams, opts ...*RequestOption) (NewShareList, error) {
	if params == nil {
		params = &NewShareParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName:  NewShareAPIName,
		Params:   &newShareRequestParams{NewShareParams: params},
		Fields:   strings.Join(params.Fields, ","),
		Paginate: true,
		PageSize: newSharePageSize,
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(NewShareList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
