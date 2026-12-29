package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the stk_managers response.
const (
	StockManagersFieldTSCode    = "ts_code"
	StockManagersFieldAnnDate   = "ann_date"
	StockManagersFieldName      = "name"
	StockManagersFieldGender    = "gender"
	StockManagersFieldLev       = "lev"
	StockManagersFieldTitle     = "title"
	StockManagersFieldEdu       = "edu"
	StockManagersFieldNational  = "national"
	StockManagersFieldBirthday  = "birthday"
	StockManagersFieldBeginDate = "begin_date"
	StockManagersFieldEndDate   = "end_date"
	StockManagersFieldResume    = "resume"
)

// Values accepted by the stk_managers API.
var stockManagersFields = []string{
	StockManagersFieldTSCode,
	StockManagersFieldAnnDate,
	StockManagersFieldName,
	StockManagersFieldGender,
	StockManagersFieldLev,
	StockManagersFieldTitle,
	StockManagersFieldEdu,
	StockManagersFieldNational,
	StockManagersFieldBirthday,
	StockManagersFieldBeginDate,
	StockManagersFieldEndDate,
	StockManagersFieldResume,
}

// stockManagersAPIName is the name of the stk_managers API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockManagersAPIName = "stk_managers"

// StockManagersParams holds the input parameters of the stk_managers API.
type StockManagersParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// AnnDate is the announcement date, formatted as YYYYMMDD.
	AnnDate string `json:"ann_date,omitempty"`
	// StartDate is the first announcement date of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last announcement date of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockManagersParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("stk_managers: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(stockManagersAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDate(stockManagersAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockManagersAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockManagersFields, field) {
			return fmt.Errorf("stk_managers: unknown field %q", field)
		}
	}

	return nil
}

// StockManagersItem is one row of the stk_managers response.
type StockManagersItem struct {
	TSCode    string `json:"ts_code"`
	AnnDate   string `json:"ann_date"`
	Name      string `json:"name"`
	Gender    string `json:"gender"`
	Lev       string `json:"lev"`
	Title     string `json:"title"`
	Edu       string `json:"edu"`
	National  string `json:"national"`
	Birthday  string `json:"birthday"`
	BeginDate string `json:"begin_date"`
	EndDate   string `json:"end_date"`
	Resume    string `json:"resume"`
}

// StockManagersList is a list of stk_managers rows.
type StockManagersList []*StockManagersItem

// Managers returns the management of the listed companies, including the
// name, the position, the education and the resume of every manager. The
// resume column is not returned by default, request it with Fields.
//
// API: stk_managers, see https://tushare.pro/document/2?doc_id=193.
// The API requires 2000 points, 5000 points raise its frequency, and it
// documents no row limit, so the request is not paginated and falls back to
// the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) Managers(ctx context.Context, params *StockManagersParams, opts ...*RequestOption) (StockManagersList, error) {
	if params == nil {
		params = &StockManagersParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockManagersAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockManagersList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
