package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the hm_list response.
const (
	StockHotMoneyListFieldName = "name"
	StockHotMoneyListFieldDesc = "desc"
	StockHotMoneyListFieldOrgs = "orgs"
)

// Values accepted by the hm_list API.
var StockHotMoneyListFields = []string{
	StockHotMoneyListFieldName,
	StockHotMoneyListFieldDesc,
	StockHotMoneyListFieldOrgs,
}

// StockHotMoneyListAPIName is the name of the hm_list API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockHotMoneyListAPIName = "hm_list"

// StockHotMoneyListParams holds the input parameters of the hm_list API.
// Every parameter is optional.
type StockHotMoneyListParams struct {
	// Name is the name of the hot money trader.
	Name string `json:"name,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockHotMoneyListParams) validate() error {
	for _, field := range p.Fields {
		if !slices.Contains(StockHotMoneyListFields, field) {
			return fmt.Errorf("hm_list: unknown field %q", field)
		}
	}

	return nil
}

// StockHotMoneyListItem is one row of the hm_list response.
type StockHotMoneyListItem struct {
	Name string `json:"name"`
	Desc string `json:"desc"`
	Orgs string `json:"orgs"`
}

// StockHotMoneyListList is a list of hm_list rows.
type StockHotMoneyListList []*StockHotMoneyListItem

// HotMoneyList returns the directory of the hot money traders.
//
// API: hm_list, see https://tushare.pro/document/2?doc_id=311.
// The API requires 5000 points and returns at most 1000 rows per request, the
// directory holds fewer than 500 traders. It documents no limit and offset, so
// the request is not paginated, and no frequency limit, so it falls back to the
// base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) HotMoneyList(ctx context.Context, params *StockHotMoneyListParams, opts ...*RequestOption) (StockHotMoneyListList, error) {
	if params == nil {
		params = &StockHotMoneyListParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockHotMoneyListAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockHotMoneyListList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
