package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the cn_schedule response.
const (
	CNEconomicReleaseScheduleFieldMonth       = "month"
	CNEconomicReleaseScheduleFieldPublishDate = "publish_date"
	CNEconomicReleaseScheduleFieldTitle       = "title"
	CNEconomicReleaseScheduleFieldIssuingOrg  = "issuing_org"
	CNEconomicReleaseScheduleFieldDataAPI     = "data_api"
)

// Values accepted by the cn_schedule API.
var CnEconomicReleaseScheduleFields = []string{
	CNEconomicReleaseScheduleFieldMonth,
	CNEconomicReleaseScheduleFieldPublishDate,
	CNEconomicReleaseScheduleFieldTitle,
	CNEconomicReleaseScheduleFieldIssuingOrg,
	CNEconomicReleaseScheduleFieldDataAPI,
}

// CnEconomicReleaseScheduleAPIName is the name of the cn_schedule API, it also keys the
// rate limit declared by the API in apiRateLimits.
const CnEconomicReleaseScheduleAPIName = "cn_schedule"

// CNEconomicReleaseScheduleParams holds the input parameters of the cn_schedule API.
// Every parameter is optional.
type CNEconomicReleaseScheduleParams struct {
	// Month is the month of the releases, formatted as YYYYMM.
	Month string `json:"m,omitempty"`
	// Title is the name of the released data.
	Title string `json:"title,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *CNEconomicReleaseScheduleParams) validate() error {
	for _, field := range p.Fields {
		if !slices.Contains(CnEconomicReleaseScheduleFields, field) {
			return fmt.Errorf("cn_schedule: unknown field %q", field)
		}
	}

	return nil
}

// CNEconomicReleaseScheduleItem is one row of the cn_schedule response.
type CNEconomicReleaseScheduleItem struct {
	Month       string `json:"month"`
	PublishDate string `json:"publish_date"`
	Title       string `json:"title"`
	IssuingOrg  string `json:"issuing_org"`
	DataAPI     string `json:"data_api"`
}

// CNEconomicReleaseScheduleList is a list of cn_schedule rows.
type CNEconomicReleaseScheduleList []*CNEconomicReleaseScheduleItem

// CNEconomicReleaseSchedule returns the release schedule of the economic data
// of China and the Tushare API that returns the data.
//
// API: cn_schedule, see https://tushare.pro/document/2?doc_id=461.
// The API requires 2000 points and returns at most 3000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) CNEconomicReleaseSchedule(ctx context.Context, params *CNEconomicReleaseScheduleParams, opts ...*RequestOption) (CNEconomicReleaseScheduleList, error) {
	if params == nil {
		params = &CNEconomicReleaseScheduleParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: CnEconomicReleaseScheduleAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(CNEconomicReleaseScheduleList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
