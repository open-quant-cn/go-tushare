package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the index_classify response.
const (
	IndexIndustryClassificationSWFieldIndexCode    = "index_code"
	IndexIndustryClassificationSWFieldIndustryName = "industry_name"
	IndexIndustryClassificationSWFieldParentCode   = "parent_code"
	IndexIndustryClassificationSWFieldLevel        = "level"
	IndexIndustryClassificationSWFieldIndustryCode = "industry_code"
	IndexIndustryClassificationSWFieldIsPub        = "is_pub"
	IndexIndustryClassificationSWFieldSrc          = "src"
)

// Values accepted by the index_classify API.
var indexIndustryClassificationSWFields = []string{
	IndexIndustryClassificationSWFieldIndexCode,
	IndexIndustryClassificationSWFieldIndustryName,
	IndexIndustryClassificationSWFieldParentCode,
	IndexIndustryClassificationSWFieldLevel,
	IndexIndustryClassificationSWFieldIndustryCode,
	IndexIndustryClassificationSWFieldIsPub,
	IndexIndustryClassificationSWFieldSrc,
}

// indexIndustryClassificationSWAPIName is the name of the index_classify API, it also keys the
// rate limit declared by the API in apiRateLimits.
const indexIndustryClassificationSWAPIName = "index_classify"

// IndexIndustryClassificationSWLevel is the level of an industry of the Shenwan classification.
type IndexIndustryClassificationSWLevel string

// Values accepted by IndexIndustryClassificationSWLevel.
const (
	IndexIndustryClassificationSWLevelL1 IndexIndustryClassificationSWLevel = "L1"
	IndexIndustryClassificationSWLevelL2 IndexIndustryClassificationSWLevel = "L2"
	IndexIndustryClassificationSWLevelL3 IndexIndustryClassificationSWLevel = "L3"
)

// indexIndustryClassificationSWLevels are the levels accepted by the index_classify API.
var indexIndustryClassificationSWLevels = []IndexIndustryClassificationSWLevel{
	IndexIndustryClassificationSWLevelL1,
	IndexIndustryClassificationSWLevelL2,
	IndexIndustryClassificationSWLevelL3,
}

// IndexIndustryClassificationSWSrc is the version of the Shenwan classification.
type IndexIndustryClassificationSWSrc string

// Values accepted by IndexIndustryClassificationSWSrc.
const (
	IndexIndustryClassificationSWSrcSW2014 IndexIndustryClassificationSWSrc = "SW2014"
	IndexIndustryClassificationSWSrcSW2021 IndexIndustryClassificationSWSrc = "SW2021"
)

// indexIndustryClassificationSWSrcs are the versions accepted by the index_classify API.
var indexIndustryClassificationSWSrcs = []IndexIndustryClassificationSWSrc{
	IndexIndustryClassificationSWSrcSW2014,
	IndexIndustryClassificationSWSrcSW2021,
}

// IndexIndustryClassificationSWParams holds the input parameters of the index_classify API.
// Every parameter is optional.
type IndexIndustryClassificationSWParams struct {
	// IndexCode is the code of the industry index, the API does not document its format, so it is sent as is.
	IndexCode string `json:"index_code,omitempty"`
	// Level selects the level of the industries.
	Level IndexIndustryClassificationSWLevel `json:"level,omitempty"`
	// ParentCode is the code of the parent industry, the parent of a first level industry is 0.
	ParentCode string `json:"parent_code,omitempty"`
	// Src selects the version of the classification, it defaults to SW2014.
	Src IndexIndustryClassificationSWSrc `json:"src,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *IndexIndustryClassificationSWParams) validate() error {
	if p.Level != "" && !slices.Contains(indexIndustryClassificationSWLevels, p.Level) {
		return fmt.Errorf("index_classify: invalid level %q", p.Level)
	}
	if p.Src != "" && !slices.Contains(indexIndustryClassificationSWSrcs, p.Src) {
		return fmt.Errorf("index_classify: invalid src %q", p.Src)
	}
	for _, field := range p.Fields {
		if !slices.Contains(indexIndustryClassificationSWFields, field) {
			return fmt.Errorf("index_classify: unknown field %q", field)
		}
	}

	return nil
}

// IndexIndustryClassificationSWItem is one row of the index_classify response.
type IndexIndustryClassificationSWItem struct {
	IndexCode    string `json:"index_code"`
	IndustryName string `json:"industry_name"`
	ParentCode   string `json:"parent_code"`
	Level        string `json:"level"`
	IndustryCode string `json:"industry_code"`
	IsPub        string `json:"is_pub"`
	Src          string `json:"src"`
}

// IndexIndustryClassificationSWList is a list of index_classify rows.
type IndexIndustryClassificationSWList []*IndexIndustryClassificationSWItem

// IndustryClassificationSW returns the industry classification of Shenwan,
// the 2014 version is returned by default and the 2021 version needs the Src
// parameter.
//
// API: index_classify, see https://tushare.pro/document/2?doc_id=181.
// The API requires 2000 points. It documents no limit and offset, so the
// request is not paginated, and no frequency limit, so it falls back to the
// base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *IndexAPI) IndustryClassificationSW(ctx context.Context, params *IndexIndustryClassificationSWParams, opts ...*RequestOption) (IndexIndustryClassificationSWList, error) {
	if params == nil {
		params = &IndexIndustryClassificationSWParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: indexIndustryClassificationSWAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(IndexIndustryClassificationSWList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
