package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the ci_index_member response.
const (
	IndexIndustryMemberCIFieldL1Code  = "l1_code"
	IndexIndustryMemberCIFieldL1Name  = "l1_name"
	IndexIndustryMemberCIFieldL2Code  = "l2_code"
	IndexIndustryMemberCIFieldL2Name  = "l2_name"
	IndexIndustryMemberCIFieldL3Code  = "l3_code"
	IndexIndustryMemberCIFieldL3Name  = "l3_name"
	IndexIndustryMemberCIFieldTSCode  = "ts_code"
	IndexIndustryMemberCIFieldName    = "name"
	IndexIndustryMemberCIFieldInDate  = "in_date"
	IndexIndustryMemberCIFieldOutDate = "out_date"
	IndexIndustryMemberCIFieldIsNew   = "is_new"
)

// Values accepted by the ci_index_member API.
var indexIndustryMemberCIFields = []string{
	IndexIndustryMemberCIFieldL1Code,
	IndexIndustryMemberCIFieldL1Name,
	IndexIndustryMemberCIFieldL2Code,
	IndexIndustryMemberCIFieldL2Name,
	IndexIndustryMemberCIFieldL3Code,
	IndexIndustryMemberCIFieldL3Name,
	IndexIndustryMemberCIFieldTSCode,
	IndexIndustryMemberCIFieldName,
	IndexIndustryMemberCIFieldInDate,
	IndexIndustryMemberCIFieldOutDate,
	IndexIndustryMemberCIFieldIsNew,
}

// indexIndustryMemberCIAPIName is the name of the ci_index_member API, it also keys the
// rate limit declared by the API in apiRateLimits.
const indexIndustryMemberCIAPIName = "ci_index_member"

// IndexIndustryMemberCIIsNew reports whether a stock is still a member of an industry.
type IndexIndustryMemberCIIsNew string

// Values accepted by IndexIndustryMemberCIIsNew.
const (
	IndexIndustryMemberCIIsNewYes IndexIndustryMemberCIIsNew = "Y"
	IndexIndustryMemberCIIsNewNo  IndexIndustryMemberCIIsNew = "N"
)

// indexIndustryMemberCIIsNews are the values accepted by the ci_index_member API.
var indexIndustryMemberCIIsNews = []IndexIndustryMemberCIIsNew{
	IndexIndustryMemberCIIsNewYes,
	IndexIndustryMemberCIIsNewNo,
}

// IndexIndustryMemberCIParams holds the input parameters of the ci_index_member API.
// Every parameter is optional.
type IndexIndustryMemberCIParams struct {
	// L1Code is the code of the first level industry, the API does not document its format, so it is sent as is.
	L1Code string `json:"l1_code,omitempty"`
	// L2Code is the code of the second level industry, the API does not document its format, so it is sent as is.
	L2Code string `json:"l2_code,omitempty"`
	// L3Code is the code of the third level industry, the API does not document its format, so it is sent as is.
	L3Code string `json:"l3_code,omitempty"`
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// IsNew selects the latest members or every member, it defaults to Y.
	IsNew IndexIndustryMemberCIIsNew `json:"is_new,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *IndexIndustryMemberCIParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("ci_index_member: invalid ts_code %q", p.TSCode)
	}
	if p.IsNew != "" && !slices.Contains(indexIndustryMemberCIIsNews, p.IsNew) {
		return fmt.Errorf("ci_index_member: invalid is_new %q", p.IsNew)
	}
	for _, field := range p.Fields {
		if !slices.Contains(indexIndustryMemberCIFields, field) {
			return fmt.Errorf("ci_index_member: unknown field %q", field)
		}
	}

	return nil
}

// IndexIndustryMemberCIItem is one row of the ci_index_member response.
type IndexIndustryMemberCIItem struct {
	L1Code  string `json:"l1_code"`
	L1Name  string `json:"l1_name"`
	L2Code  string `json:"l2_code"`
	L2Name  string `json:"l2_name"`
	L3Code  string `json:"l3_code"`
	L3Name  string `json:"l3_name"`
	TSCode  string `json:"ts_code"`
	Name    string `json:"name"`
	InDate  string `json:"in_date"`
	OutDate string `json:"out_date"`
	IsNew   string `json:"is_new"`
}

// IndexIndustryMemberCIList is a list of ci_index_member rows.
type IndexIndustryMemberCIList []*IndexIndustryMemberCIItem

// IndustryMemberCI returns the members of the industries of CITIC, the
// industries are extracted by their code and the industries of a stock are
// extracted by its code.
//
// API: ci_index_member, see https://tushare.pro/document/2?doc_id=373.
// The API requires 5000 points and returns at most 5000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *IndexAPI) IndustryMemberCI(ctx context.Context, params *IndexIndustryMemberCIParams, opts ...*RequestOption) (IndexIndustryMemberCIList, error) {
	if params == nil {
		params = &IndexIndustryMemberCIParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: indexIndustryMemberCIAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(IndexIndustryMemberCIList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
