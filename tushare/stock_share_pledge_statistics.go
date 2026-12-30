package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the pledge_stat response.
const (
	StockSharePledgeStatisticsFieldTSCode       = "ts_code"
	StockSharePledgeStatisticsFieldEndDate      = "end_date"
	StockSharePledgeStatisticsFieldPledgeCount  = "pledge_count"
	StockSharePledgeStatisticsFieldUnrestPledge = "unrest_pledge"
	StockSharePledgeStatisticsFieldRestPledge   = "rest_pledge"
	StockSharePledgeStatisticsFieldTotalShare   = "total_share"
	StockSharePledgeStatisticsFieldPledgeRatio  = "pledge_ratio"
)

// Values accepted by the pledge_stat API.
var StockSharePledgeStatisticsFields = []string{
	StockSharePledgeStatisticsFieldTSCode,
	StockSharePledgeStatisticsFieldEndDate,
	StockSharePledgeStatisticsFieldPledgeCount,
	StockSharePledgeStatisticsFieldUnrestPledge,
	StockSharePledgeStatisticsFieldRestPledge,
	StockSharePledgeStatisticsFieldTotalShare,
	StockSharePledgeStatisticsFieldPledgeRatio,
}

// StockSharePledgeStatisticsAPIName is the name of the pledge_stat API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockSharePledgeStatisticsAPIName = "pledge_stat"

// StockSharePledgeStatisticsParams holds the input parameters of the pledge_stat API.
// Every parameter is optional.
type StockSharePledgeStatisticsParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// EndDate is the cutoff date of the statistics, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockSharePledgeStatisticsParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("pledge_stat: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(StockSharePledgeStatisticsAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockSharePledgeStatisticsFields, field) {
			return fmt.Errorf("pledge_stat: unknown field %q", field)
		}
	}

	return nil
}

// StockSharePledgeStatisticsItem is one row of the pledge_stat response.
type StockSharePledgeStatisticsItem struct {
	TSCode       string  `json:"ts_code"`
	EndDate      string  `json:"end_date"`
	PledgeCount  int     `json:"pledge_count"`
	UnrestPledge float64 `json:"unrest_pledge"`
	RestPledge   float64 `json:"rest_pledge"`
	TotalShare   float64 `json:"total_share"`
	PledgeRatio  float64 `json:"pledge_ratio"`
}

// StockSharePledgeStatisticsList is a list of pledge_stat rows.
type StockSharePledgeStatisticsList []*StockSharePledgeStatisticsItem

// SharePledgeStatistics returns the share pledge statistics of the listed
// companies. The parameters select the stocks and the cutoff dates to fetch,
// every parameter is optional.
//
// API: pledge_stat, see https://tushare.pro/document/2?doc_id=110.
// The API requires 2000 points and returns at most 1000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) SharePledgeStatistics(ctx context.Context, params *StockSharePledgeStatisticsParams, opts ...*RequestOption) (StockSharePledgeStatisticsList, error) {
	if params == nil {
		params = &StockSharePledgeStatisticsParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockSharePledgeStatisticsAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockSharePledgeStatisticsList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
