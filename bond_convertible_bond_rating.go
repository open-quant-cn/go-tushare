package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the cb_rating response.
const (
	ConvertibleBondRatingFieldTSCode        = "ts_code"
	ConvertibleBondRatingFieldAnnDate       = "ann_date"
	ConvertibleBondRatingFieldRatingDate    = "rating_date"
	ConvertibleBondRatingFieldRatingComName = "rating_com_name"
	ConvertibleBondRatingFieldRatingWay     = "rating_way"
	ConvertibleBondRatingFieldRatingType    = "rating_type"
	ConvertibleBondRatingFieldRating        = "rating"
	ConvertibleBondRatingFieldRatingOutlook = "rating_outlook"
)

// Values accepted by the cb_rating API.
var convertibleBondRatingFields = []string{
	ConvertibleBondRatingFieldTSCode,
	ConvertibleBondRatingFieldAnnDate,
	ConvertibleBondRatingFieldRatingDate,
	ConvertibleBondRatingFieldRatingComName,
	ConvertibleBondRatingFieldRatingWay,
	ConvertibleBondRatingFieldRatingType,
	ConvertibleBondRatingFieldRating,
	ConvertibleBondRatingFieldRatingOutlook,
}

// convertibleBondRatingAPIName is the name of the cb_rating API, it also keys the
// rate limit declared by the API in apiRateLimits.
const convertibleBondRatingAPIName = "cb_rating"

// ConvertibleBondRatingParams holds the input parameters of the cb_rating API.
// TSCode is required.
type ConvertibleBondRatingParams struct {
	// TSCode is the TS code of a convertible bond, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *ConvertibleBondRatingParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("cb_rating: ts_code is required")
	}
	if !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("cb_rating: invalid ts_code %q", p.TSCode)
	}
	for _, field := range p.Fields {
		if !slices.Contains(convertibleBondRatingFields, field) {
			return fmt.Errorf("cb_rating: unknown field %q", field)
		}
	}

	return nil
}

// ConvertibleBondRatingItem is one row of the cb_rating response.
type ConvertibleBondRatingItem struct {
	TSCode        string `json:"ts_code"`
	AnnDate       string `json:"ann_date"`
	RatingDate    string `json:"rating_date"`
	RatingComName string `json:"rating_com_name"`
	RatingWay     string `json:"rating_way"`
	RatingType    string `json:"rating_type"`
	Rating        string `json:"rating"`
	RatingOutlook string `json:"rating_outlook"`
}

// ConvertibleBondRatingList is a list of cb_rating rows.
type ConvertibleBondRatingList []*ConvertibleBondRatingItem

// ConvertibleBondRating returns the rating history of the convertible bonds.
//
// API: cb_rating, see https://tushare.pro/document/2?doc_id=458.
// The API requires 2000 points, requires ts_code and returns at most 3000 rows
// per request. It documents no limit and offset, so the request is not
// paginated, and no frequency limit, so it falls back to the base rate limit
// of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *BondAPI) ConvertibleBondRating(ctx context.Context, params *ConvertibleBondRatingParams, opts ...*RequestOption) (ConvertibleBondRatingList, error) {
	if params == nil {
		params = &ConvertibleBondRatingParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: convertibleBondRatingAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(ConvertibleBondRatingList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
