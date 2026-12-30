package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Fields of the fintech_award response.
const (
	FinTechAwardFieldYear           = "year"
	FinTechAwardFieldSeqNo          = "seq_no"
	FinTechAwardFieldProjectName    = "project_name"
	FinTechAwardFieldLeadOrg        = "lead_org"
	FinTechAwardFieldParticipantOrg = "participant_org"
	FinTechAwardFieldContributors   = "contributors"
	FinTechAwardFieldAwardGrade     = "award_grade"
)

// Values accepted by the fintech_award API.
var FinTechAwardFields = []string{
	FinTechAwardFieldYear,
	FinTechAwardFieldSeqNo,
	FinTechAwardFieldProjectName,
	FinTechAwardFieldLeadOrg,
	FinTechAwardFieldParticipantOrg,
	FinTechAwardFieldContributors,
	FinTechAwardFieldAwardGrade,
}

// FinTechAwardAPIName is the name of the fintech_award API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FinTechAwardAPIName = "fintech_award"

// finTechAwardYearLayout is the layout of the year parameters of the
// fintech_award API.
const finTechAwardYearLayout = "2006"

// validateFinTechAwardYear checks that a year parameter of the fintech_award
// API is empty or a year formatted as YYYY.
func validateFinTechAwardYear(name, value string) error {
	if value == "" {
		return nil
	}
	if _, err := time.Parse(finTechAwardYearLayout, value); err != nil {
		return fmt.Errorf("%s: invalid %s %q, expected YYYY", FinTechAwardAPIName, name, value)
	}

	return nil
}

// FinTechAwardParams holds the input parameters of the fintech_award API.
// Every parameter is optional.
type FinTechAwardParams struct {
	// Year is the year of the award, formatted as YYYY.
	Year string `json:"year,omitempty"`
	// Org is the full name of the organization.
	Org string `json:"org,omitempty"`
	// StartYear is the first year of the range, formatted as YYYY.
	StartYear string `json:"start_year,omitempty"`
	// EndYear is the last year of the range, formatted as YYYY.
	EndYear string `json:"end_year,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FinTechAwardParams) validate() error {
	if err := validateFinTechAwardYear("year", p.Year); err != nil {
		return err
	}
	if err := validateFinTechAwardYear("start_year", p.StartYear); err != nil {
		return err
	}
	if err := validateFinTechAwardYear("end_year", p.EndYear); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(FinTechAwardFields, field) {
			return fmt.Errorf("fintech_award: unknown field %q", field)
		}
	}

	return nil
}

// FinTechAwardItem is one row of the fintech_award response.
type FinTechAwardItem struct {
	Year           string `json:"year"`
	SeqNo          int    `json:"seq_no"`
	ProjectName    string `json:"project_name"`
	LeadOrg        string `json:"lead_org"`
	ParticipantOrg string `json:"participant_org"`
	Contributors   string `json:"contributors"`
	AwardGrade     string `json:"award_grade"`
}

// FinTechAwardList is a list of fintech_award rows.
type FinTechAwardList []*FinTechAwardItem

// FinTechAward returns the winners of the Financial Technology Development
// Award of the past years, the data of the last six years is available.
//
// API: fintech_award, see https://tushare.pro/document/2?doc_id=534.
// The API is free and returns all the data in one request. It documents no
// limit and offset, so the request is not paginated, and no frequency limit,
// so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *CorpusAPI) FinTechAward(ctx context.Context, params *FinTechAwardParams, opts ...*RequestOption) (FinTechAwardList, error) {
	if params == nil {
		params = &FinTechAwardParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FinTechAwardAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FinTechAwardList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
