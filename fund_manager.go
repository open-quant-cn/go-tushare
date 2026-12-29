package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fund_manager response.
const (
	FundManagerFieldTSCode      = "ts_code"
	FundManagerFieldAnnDate     = "ann_date"
	FundManagerFieldName        = "name"
	FundManagerFieldGender      = "gender"
	FundManagerFieldBirthYear   = "birth_year"
	FundManagerFieldEdu         = "edu"
	FundManagerFieldNationality = "nationality"
	FundManagerFieldBeginDate   = "begin_date"
	FundManagerFieldEndDate     = "end_date"
	FundManagerFieldResume      = "resume"
)

// Values accepted by the fund_manager API.
var fundManagerFields = []string{
	FundManagerFieldTSCode,
	FundManagerFieldAnnDate,
	FundManagerFieldName,
	FundManagerFieldGender,
	FundManagerFieldBirthYear,
	FundManagerFieldEdu,
	FundManagerFieldNationality,
	FundManagerFieldBeginDate,
	FundManagerFieldEndDate,
	FundManagerFieldResume,
}

// fundManagerAPIName is the name of the fund_manager API, it also keys the
// rate limit declared by the API in apiRateLimits.
const fundManagerAPIName = "fund_manager"

// fundManagerPageSize is the number of rows of a page, the API returns at most
// 5000 rows per call.
const fundManagerPageSize = 5000

// FundManagerParams holds the input parameters of the fund_manager API.
// Every parameter is optional.
type FundManagerParams struct {
	// TSCode is the TS fund code, several codes separated by commas are accepted, the API does not document its format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// AnnDate is the day of the announcement, formatted as YYYYMMDD.
	AnnDate string `json:"ann_date,omitempty"`
	// Name is the name of a fund manager.
	Name string `json:"name,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FundManagerParams) validate() error {
	if err := validateDate(fundManagerAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(fundManagerFields, field) {
			return fmt.Errorf("fund_manager: unknown field %q", field)
		}
	}

	return nil
}

// FundManagerItem is one row of the fund_manager response.
type FundManagerItem struct {
	TSCode      string `json:"ts_code"`
	AnnDate     string `json:"ann_date"`
	Name        string `json:"name"`
	Gender      string `json:"gender"`
	BirthYear   string `json:"birth_year"`
	Edu         string `json:"edu"`
	Nationality string `json:"nationality"`
	BeginDate   string `json:"begin_date"`
	EndDate     string `json:"end_date"`
	Resume      string `json:"resume"`
}

// FundManagerList is a list of fund_manager rows.
type FundManagerList []*FundManagerItem

// fundManagerRequestParams are the params of a fund_manager page.
type fundManagerRequestParams struct {
	*FundManagerParams
	page
}

// Manager returns the fund managers of the public funds, the resume of every
// manager is returned as well.
//
// API: fund_manager, see https://tushare.pro/document/2?doc_id=208.
// The API requires 500 points, 2000 points raise the frequency limit, and it
// returns at most 5000 rows per request. It documents limit and offset, so the
// request is paginated with 5000 rows per page. It documents no requests per
// minute, so every page falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) Manager(ctx context.Context, params *FundManagerParams, opts ...*RequestOption) (FundManagerList, error) {
	if params == nil {
		params = &FundManagerParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName:  fundManagerAPIName,
		Params:   &fundManagerRequestParams{FundManagerParams: params},
		Fields:   strings.Join(params.Fields, ","),
		Paginate: true,
		PageSize: fundManagerPageSize,
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundManagerList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
