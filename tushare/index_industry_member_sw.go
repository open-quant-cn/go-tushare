package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the index_member_all response.
const (
	IndexIndustryMemberSWFieldL1Code  = "l1_code"
	IndexIndustryMemberSWFieldL1Name  = "l1_name"
	IndexIndustryMemberSWFieldL2Code  = "l2_code"
	IndexIndustryMemberSWFieldL2Name  = "l2_name"
	IndexIndustryMemberSWFieldL3Code  = "l3_code"
	IndexIndustryMemberSWFieldL3Name  = "l3_name"
	IndexIndustryMemberSWFieldTSCode  = "ts_code"
	IndexIndustryMemberSWFieldName    = "name"
	IndexIndustryMemberSWFieldInDate  = "in_date"
	IndexIndustryMemberSWFieldOutDate = "out_date"
	IndexIndustryMemberSWFieldIsNew   = "is_new"
)

// Values accepted by the index_member_all API.
var indexIndustryMemberSWFields = []string{
	IndexIndustryMemberSWFieldL1Code,
	IndexIndustryMemberSWFieldL1Name,
	IndexIndustryMemberSWFieldL2Code,
	IndexIndustryMemberSWFieldL2Name,
	IndexIndustryMemberSWFieldL3Code,
	IndexIndustryMemberSWFieldL3Name,
	IndexIndustryMemberSWFieldTSCode,
	IndexIndustryMemberSWFieldName,
	IndexIndustryMemberSWFieldInDate,
	IndexIndustryMemberSWFieldOutDate,
	IndexIndustryMemberSWFieldIsNew,
}

// indexIndustryMemberSWAPIName is the name of the index_member_all API, it also keys the
// rate limit declared by the API in apiRateLimits.
const indexIndustryMemberSWAPIName = "index_member_all"

// IndexIndustryMemberSWIsNew reports whether a stock is still a member of an industry.
type IndexIndustryMemberSWIsNew string

// Values accepted by IndexIndustryMemberSWIsNew.
const (
	IndexIndustryMemberSWIsNewYes IndexIndustryMemberSWIsNew = "Y"
	IndexIndustryMemberSWIsNewNo  IndexIndustryMemberSWIsNew = "N"
)

// indexIndustryMemberSWIsNews are the values accepted by the index_member_all API.
var indexIndustryMemberSWIsNews = []IndexIndustryMemberSWIsNew{
	IndexIndustryMemberSWIsNewYes,
	IndexIndustryMemberSWIsNewNo,
}

// IndexIndustryMemberSWParams holds the input parameters of the index_member_all API.
// Every parameter is optional.
type IndexIndustryMemberSWParams struct {
	// L1Code is the code of the first level industry, the API does not document its format, so it is sent as is.
	L1Code string `json:"l1_code,omitempty"`
	// L2Code is the code of the second level industry, the API does not document its format, so it is sent as is.
	L2Code string `json:"l2_code,omitempty"`
	// L3Code is the code of the third level industry, the API does not document its format, so it is sent as is.
	L3Code string `json:"l3_code,omitempty"`
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// IsNew selects the latest members or every member, it defaults to Y.
	IsNew IndexIndustryMemberSWIsNew `json:"is_new,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *IndexIndustryMemberSWParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("index_member_all: invalid ts_code %q", p.TSCode)
	}
	if p.IsNew != "" && !slices.Contains(indexIndustryMemberSWIsNews, p.IsNew) {
		return fmt.Errorf("index_member_all: invalid is_new %q", p.IsNew)
	}
	for _, field := range p.Fields {
		if !slices.Contains(indexIndustryMemberSWFields, field) {
			return fmt.Errorf("index_member_all: unknown field %q", field)
		}
	}

	return nil
}

// IndexIndustryMemberSWItem is one row of the index_member_all response.
type IndexIndustryMemberSWItem struct {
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

// IndexIndustryMemberSWList is a list of index_member_all rows.
type IndexIndustryMemberSWList []*IndexIndustryMemberSWItem

// IndustryMemberSW returns the members of the industries of Shenwan, the
// industries are extracted by their third level code and the industries of a
// stock are extracted by its code.
//
// API: index_member_all, see https://tushare.pro/document/2?doc_id=335.
// The API requires 2000 points and returns at most 2000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *IndexAPI) IndustryMemberSW(ctx context.Context, params *IndexIndustryMemberSWParams, opts ...*RequestOption) (IndexIndustryMemberSWList, error) {
	if params == nil {
		params = &IndexIndustryMemberSWParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: indexIndustryMemberSWAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(IndexIndustryMemberSWList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
