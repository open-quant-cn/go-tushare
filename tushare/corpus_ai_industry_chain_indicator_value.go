package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the aichain_data response.
const (
	AIIndustryChainIndicatorValueFieldTSCode   = "ts_code"
	AIIndustryChainIndicatorValueFieldIndName  = "ind_name"
	AIIndustryChainIndicatorValueFieldObsDate  = "obs_date"
	AIIndustryChainIndicatorValueFieldIndValue = "ind_value"
	AIIndustryChainIndicatorValueFieldUnit     = "unit"
	AIIndustryChainIndicatorValueFieldIsFcst   = "is_fcst"
)

// Values accepted by the aichain_data API.
var (
	aiIndustryChainIndicatorValueFields = []string{
		AIIndustryChainIndicatorValueFieldTSCode,
		AIIndustryChainIndicatorValueFieldIndName,
		AIIndustryChainIndicatorValueFieldObsDate,
		AIIndustryChainIndicatorValueFieldIndValue,
		AIIndustryChainIndicatorValueFieldUnit,
		AIIndustryChainIndicatorValueFieldIsFcst,
	}
)

// aiIndustryChainIndicatorValueAPIName is the name of the aichain_data API, it also keys the
// rate limit declared by the API in apiRateLimits.
const aiIndustryChainIndicatorValueAPIName = "aichain_data"

// AIIndustryChainIndicatorValueParams holds the input parameters of the
// aichain_data API. Every parameter is optional.
type AIIndustryChainIndicatorValueParams struct {
	// TSCode is the code of the indicator.
	TSCode string `json:"ts_code,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *AIIndustryChainIndicatorValueParams) validate() error {
	if err := validateDate(aiIndustryChainIndicatorValueAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(aiIndustryChainIndicatorValueAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(aiIndustryChainIndicatorValueFields, field) {
			return fmt.Errorf("aichain_data: unknown field %q", field)
		}
	}

	return nil
}

// AIIndustryChainIndicatorValueItem is one row of the aichain_data response.
type AIIndustryChainIndicatorValueItem struct {
	TSCode   string  `json:"ts_code"`
	IndName  string  `json:"ind_name"`
	ObsDate  string  `json:"obs_date"`
	IndValue float64 `json:"ind_value"`
	Unit     string  `json:"unit"`
	IsFcst   string  `json:"is_fcst"`
}

// AIIndustryChainIndicatorValueList is a list of aichain_data rows.
type AIIndustryChainIndicatorValueList []*AIIndustryChainIndicatorValueItem

// AIIndustryChainIndicatorValue returns the time series of an indicator of
// the overseas AI industry chain.
//
// API: aichain_data, see https://tushare.pro/document/2?doc_id=551.
// The API requires a separately granted permission and returns at most 3000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *CorpusAPI) AIIndustryChainIndicatorValue(ctx context.Context, params *AIIndustryChainIndicatorValueParams, opts ...*RequestOption) (AIIndustryChainIndicatorValueList, error) {
	if params == nil {
		params = &AIIndustryChainIndicatorValueParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: aiIndustryChainIndicatorValueAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(AIIndustryChainIndicatorValueList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
