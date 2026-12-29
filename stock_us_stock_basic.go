package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the us_basic response.
const (
	USStockBasicFieldTSCode     = "ts_code"
	USStockBasicFieldName       = "name"
	USStockBasicFieldEnname     = "enname"
	USStockBasicFieldClassify   = "classify"
	USStockBasicFieldListStatus = "list_status"
	USStockBasicFieldListDate   = "list_date"
	USStockBasicFieldDelistDate = "delist_date"
	USStockBasicFieldExchange   = "exchange"
)

// Values accepted by the us_basic API.
var usStockBasicFields = []string{
	USStockBasicFieldTSCode,
	USStockBasicFieldName,
	USStockBasicFieldEnname,
	USStockBasicFieldClassify,
	USStockBasicFieldListStatus,
	USStockBasicFieldListDate,
	USStockBasicFieldDelistDate,
	USStockBasicFieldExchange,
}

// usStockBasicAPIName is the name of the us_basic API, it also keys the
// rate limit declared by the API in apiRateLimits.
const usStockBasicAPIName = "us_basic"

// usStockBasicPageSize is the number of rows of a page, the API returns at most
// 6000 rows per call.
const usStockBasicPageSize = 6000

// USStockBasicClassify is the class of a security listed on a US exchange.
type USStockBasicClassify string

// Values accepted by USStockBasicClassify.
const (
	USStockBasicClassifyADR USStockBasicClassify = "ADR"
	USStockBasicClassifyGDR USStockBasicClassify = "GDR"
	USStockBasicClassifyEQ  USStockBasicClassify = "EQ"
	USStockBasicClassifyPF  USStockBasicClassify = "PF"
)

// usStockBasicClassifies are the classes accepted by the us_basic API.
var usStockBasicClassifies = []USStockBasicClassify{
	USStockBasicClassifyADR,
	USStockBasicClassifyGDR,
	USStockBasicClassifyEQ,
	USStockBasicClassifyPF,
}

// USStockBasicListStatus is the listing status of a security listed on a US exchange.
type USStockBasicListStatus string

// Values accepted by USStockBasicListStatus.
const (
	USStockBasicListStatusListed   USStockBasicListStatus = "L"
	USStockBasicListStatusDelisted USStockBasicListStatus = "D"
	USStockBasicListStatusApproved USStockBasicListStatus = "G"
	USStockBasicListStatusPending  USStockBasicListStatus = "P"
	USStockBasicListStatusUnlisted USStockBasicListStatus = "UN"
)

// usStockBasicListStatuses are the listing statuses accepted by the us_basic API.
var usStockBasicListStatuses = []USStockBasicListStatus{
	USStockBasicListStatusListed,
	USStockBasicListStatusDelisted,
	USStockBasicListStatusApproved,
	USStockBasicListStatusPending,
	USStockBasicListStatusUnlisted,
}

// USStockBasicParams holds the input parameters of the us_basic API.
// Every parameter is optional.
type USStockBasicParams struct {
	// TSCode is the code of a US security, for example AAPL, the API does not document its format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// Classify selects the class of the securities.
	Classify USStockBasicClassify `json:"classify,omitempty"`
	// ListStatus selects the listing status of the securities, the API misspells
	// the parameter as list_stauts. It documents L, D and P as input and returns
	// G and UN as well, so every documented status is accepted.
	ListStatus USStockBasicListStatus `json:"list_stauts,omitempty"`
	// Exchange selects the exchange the securities are listed on, the API does not document the accepted values, so it is sent as is.
	Exchange string `json:"exchange,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *USStockBasicParams) validate() error {
	if p.Classify != "" && !slices.Contains(usStockBasicClassifies, p.Classify) {
		return fmt.Errorf("us_basic: invalid classify %q", p.Classify)
	}
	if p.ListStatus != "" && !slices.Contains(usStockBasicListStatuses, p.ListStatus) {
		return fmt.Errorf("us_basic: invalid list_stauts %q", p.ListStatus)
	}
	for _, field := range p.Fields {
		if !slices.Contains(usStockBasicFields, field) {
			return fmt.Errorf("us_basic: unknown field %q", field)
		}
	}

	return nil
}

// USStockBasicItem is one row of the us_basic response.
type USStockBasicItem struct {
	TSCode     string `json:"ts_code"`
	Name       string `json:"name"`
	Enname     string `json:"enname"`
	Classify   string `json:"classify"`
	ListStatus string `json:"list_status"`
	ListDate   string `json:"list_date"`
	DelistDate string `json:"delist_date"`
	Exchange   string `json:"exchange"`
}

// USStockBasicList is a list of us_basic rows.
type USStockBasicList []*USStockBasicItem

// usStockBasicRequestParams are the params of a us_basic page.
type usStockBasicRequestParams struct {
	*USStockBasicParams
	page
}

// USStockBasic returns the basic information of the securities listed on the
// main US exchanges. The codes of the US market are reused and a security can
// be listed on several markets, so the rows may contain duplicates.
//
// API: us_basic, see https://tushare.pro/document/2?doc_id=252.
// The API requires 120 points to try and 5000 points for the formal access, and
// returns at most 6000 rows per request. It documents limit and offset, so the
// request is paginated with 6000 rows per page. It documents no requests per
// minute, so every page falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) USStockBasic(ctx context.Context, params *USStockBasicParams, opts ...*RequestOption) (USStockBasicList, error) {
	if params == nil {
		params = &USStockBasicParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName:  usStockBasicAPIName,
		Params:   &usStockBasicRequestParams{USStockBasicParams: params},
		Fields:   strings.Join(params.Fields, ","),
		Paginate: true,
		PageSize: usStockBasicPageSize,
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(USStockBasicList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
