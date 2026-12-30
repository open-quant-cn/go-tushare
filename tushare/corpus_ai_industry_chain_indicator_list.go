package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the aichain_ind response.
const (
	AIIndustryChainIndicatorListFieldTSCode    = "ts_code"
	AIIndustryChainIndicatorListFieldIndName   = "ind_name"
	AIIndustryChainIndicatorListFieldCatName   = "cat_name"
	AIIndustryChainIndicatorListFieldModName   = "mod_name"
	AIIndustryChainIndicatorListFieldUnit      = "unit"
	AIIndustryChainIndicatorListFieldFreq      = "freq"
	AIIndustryChainIndicatorListFieldSrcOrg    = "src_org"
	AIIndustryChainIndicatorListFieldStartDate = "start_date"
)

// Values accepted by the aichain_ind API.
var (
	AiIndustryChainIndicatorListFields = []string{
		AIIndustryChainIndicatorListFieldTSCode,
		AIIndustryChainIndicatorListFieldIndName,
		AIIndustryChainIndicatorListFieldCatName,
		AIIndustryChainIndicatorListFieldModName,
		AIIndustryChainIndicatorListFieldUnit,
		AIIndustryChainIndicatorListFieldFreq,
		AIIndustryChainIndicatorListFieldSrcOrg,
		AIIndustryChainIndicatorListFieldStartDate,
	}
)

// AiIndustryChainIndicatorListAPIName is the name of the aichain_ind API, it also keys the
// rate limit declared by the API in apiRateLimits.
const AiIndustryChainIndicatorListAPIName = "aichain_ind"

// AIIndustryChainIndicatorListParams holds the input parameters of the
// aichain_ind API. Every parameter is optional.
type AIIndustryChainIndicatorListParams struct {
	// TSCode is the code of the indicator.
	TSCode string `json:"ts_code,omitempty"`
	// IndName is the name of the indicator.
	IndName string `json:"ind_name,omitempty"`
	// CatName is the name of the category of the indicator.
	CatName string `json:"cat_name,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *AIIndustryChainIndicatorListParams) validate() error {
	for _, field := range p.Fields {
		if !slices.Contains(AiIndustryChainIndicatorListFields, field) {
			return fmt.Errorf("aichain_ind: unknown field %q", field)
		}
	}

	return nil
}

// AIIndustryChainIndicatorListItem is one row of the aichain_ind response.
type AIIndustryChainIndicatorListItem struct {
	TSCode    string `json:"ts_code"`
	IndName   string `json:"ind_name"`
	CatName   string `json:"cat_name"`
	ModName   string `json:"mod_name"`
	Unit      string `json:"unit"`
	Freq      string `json:"freq"`
	SrcOrg    string `json:"src_org"`
	StartDate string `json:"start_date"`
}

// AIIndustryChainIndicatorListList is a list of aichain_ind rows.
type AIIndustryChainIndicatorListList []*AIIndustryChainIndicatorListItem

// AIIndustryChainIndicatorList returns the indicators of the overseas AI
// industry chain, covering the models, the computing power, the electricity
// and the applications.
//
// API: aichain_ind, see https://tushare.pro/document/2?doc_id=550.
// The API requires a separately granted permission and returns at most 3000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *CorpusAPI) AIIndustryChainIndicatorList(ctx context.Context, params *AIIndustryChainIndicatorListParams, opts ...*RequestOption) (AIIndustryChainIndicatorListList, error) {
	if params == nil {
		params = &AIIndustryChainIndicatorListParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: AiIndustryChainIndicatorListAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(AIIndustryChainIndicatorListList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
