package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the cb_issue response.
const (
	ConvertibleBondIssuanceFieldTSCode              = "ts_code"
	ConvertibleBondIssuanceFieldAnnDate             = "ann_date"
	ConvertibleBondIssuanceFieldResAnnDate          = "res_ann_date"
	ConvertibleBondIssuanceFieldPlanIssueSize       = "plan_issue_size"
	ConvertibleBondIssuanceFieldIssueSize           = "issue_size"
	ConvertibleBondIssuanceFieldIssuePrice          = "issue_price"
	ConvertibleBondIssuanceFieldIssueType           = "issue_type"
	ConvertibleBondIssuanceFieldIssueCost           = "issue_cost"
	ConvertibleBondIssuanceFieldOnlCode             = "onl_code"
	ConvertibleBondIssuanceFieldOnlName             = "onl_name"
	ConvertibleBondIssuanceFieldOnlDate             = "onl_date"
	ConvertibleBondIssuanceFieldOnlSize             = "onl_size"
	ConvertibleBondIssuanceFieldOnlPchVol           = "onl_pch_vol"
	ConvertibleBondIssuanceFieldOnlPchNum           = "onl_pch_num"
	ConvertibleBondIssuanceFieldOnlPchExcess        = "onl_pch_excess"
	ConvertibleBondIssuanceFieldOnlWinningRate      = "onl_winning_rate"
	ConvertibleBondIssuanceFieldShdRationCode       = "shd_ration_code"
	ConvertibleBondIssuanceFieldShdRationName       = "shd_ration_name"
	ConvertibleBondIssuanceFieldShdRationDate       = "shd_ration_date"
	ConvertibleBondIssuanceFieldShdRationRecordDate = "shd_ration_record_date"
	ConvertibleBondIssuanceFieldShdRationPayDate    = "shd_ration_pay_date"
	ConvertibleBondIssuanceFieldShdRationPrice      = "shd_ration_price"
	ConvertibleBondIssuanceFieldShdRationRatio      = "shd_ration_ratio"
	ConvertibleBondIssuanceFieldShdRationSize       = "shd_ration_size"
	ConvertibleBondIssuanceFieldShdRationVol        = "shd_ration_vol"
	ConvertibleBondIssuanceFieldShdRationNum        = "shd_ration_num"
	ConvertibleBondIssuanceFieldShdRationExcess     = "shd_ration_excess"
	ConvertibleBondIssuanceFieldOfflSize            = "offl_size"
	ConvertibleBondIssuanceFieldOfflDeposit         = "offl_deposit"
	ConvertibleBondIssuanceFieldOfflPchVol          = "offl_pch_vol"
	ConvertibleBondIssuanceFieldOfflPchNum          = "offl_pch_num"
	ConvertibleBondIssuanceFieldOfflPchExcess       = "offl_pch_excess"
	ConvertibleBondIssuanceFieldOfflWinningRate     = "offl_winning_rate"
	ConvertibleBondIssuanceFieldLeadUnderwriter     = "lead_underwriter"
	ConvertibleBondIssuanceFieldLeadUnderwriterVol  = "lead_underwriter_vol"
)

// Values accepted by the cb_issue API.
var ConvertibleBondIssuanceFields = []string{
	ConvertibleBondIssuanceFieldTSCode,
	ConvertibleBondIssuanceFieldAnnDate,
	ConvertibleBondIssuanceFieldResAnnDate,
	ConvertibleBondIssuanceFieldPlanIssueSize,
	ConvertibleBondIssuanceFieldIssueSize,
	ConvertibleBondIssuanceFieldIssuePrice,
	ConvertibleBondIssuanceFieldIssueType,
	ConvertibleBondIssuanceFieldIssueCost,
	ConvertibleBondIssuanceFieldOnlCode,
	ConvertibleBondIssuanceFieldOnlName,
	ConvertibleBondIssuanceFieldOnlDate,
	ConvertibleBondIssuanceFieldOnlSize,
	ConvertibleBondIssuanceFieldOnlPchVol,
	ConvertibleBondIssuanceFieldOnlPchNum,
	ConvertibleBondIssuanceFieldOnlPchExcess,
	ConvertibleBondIssuanceFieldOnlWinningRate,
	ConvertibleBondIssuanceFieldShdRationCode,
	ConvertibleBondIssuanceFieldShdRationName,
	ConvertibleBondIssuanceFieldShdRationDate,
	ConvertibleBondIssuanceFieldShdRationRecordDate,
	ConvertibleBondIssuanceFieldShdRationPayDate,
	ConvertibleBondIssuanceFieldShdRationPrice,
	ConvertibleBondIssuanceFieldShdRationRatio,
	ConvertibleBondIssuanceFieldShdRationSize,
	ConvertibleBondIssuanceFieldShdRationVol,
	ConvertibleBondIssuanceFieldShdRationNum,
	ConvertibleBondIssuanceFieldShdRationExcess,
	ConvertibleBondIssuanceFieldOfflSize,
	ConvertibleBondIssuanceFieldOfflDeposit,
	ConvertibleBondIssuanceFieldOfflPchVol,
	ConvertibleBondIssuanceFieldOfflPchNum,
	ConvertibleBondIssuanceFieldOfflPchExcess,
	ConvertibleBondIssuanceFieldOfflWinningRate,
	ConvertibleBondIssuanceFieldLeadUnderwriter,
	ConvertibleBondIssuanceFieldLeadUnderwriterVol,
}

// ConvertibleBondIssuanceAPIName is the name of the cb_issue API, it also keys the
// rate limit declared by the API in apiRateLimits.
const ConvertibleBondIssuanceAPIName = "cb_issue"

// ConvertibleBondIssuanceParams holds the input parameters of the cb_issue API.
// Every parameter is optional.
type ConvertibleBondIssuanceParams struct {
	// TSCode is the TS code of a convertible bond, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// AnnDate is the day of the issuance announcement, formatted as YYYYMMDD.
	AnnDate string `json:"ann_date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *ConvertibleBondIssuanceParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("cb_issue: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(ConvertibleBondIssuanceAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDate(ConvertibleBondIssuanceAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(ConvertibleBondIssuanceAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(ConvertibleBondIssuanceFields, field) {
			return fmt.Errorf("cb_issue: unknown field %q", field)
		}
	}

	return nil
}

// ConvertibleBondIssuanceItem is one row of the cb_issue response.
type ConvertibleBondIssuanceItem struct {
	TSCode              string  `json:"ts_code"`
	AnnDate             string  `json:"ann_date"`
	ResAnnDate          string  `json:"res_ann_date"`
	PlanIssueSize       float64 `json:"plan_issue_size"`
	IssueSize           float64 `json:"issue_size"`
	IssuePrice          float64 `json:"issue_price"`
	IssueType           string  `json:"issue_type"`
	IssueCost           float64 `json:"issue_cost"`
	OnlCode             string  `json:"onl_code"`
	OnlName             string  `json:"onl_name"`
	OnlDate             string  `json:"onl_date"`
	OnlSize             float64 `json:"onl_size"`
	OnlPchVol           float64 `json:"onl_pch_vol"`
	OnlPchNum           int     `json:"onl_pch_num"`
	OnlPchExcess        float64 `json:"onl_pch_excess"`
	OnlWinningRate      float64 `json:"onl_winning_rate"`
	ShdRationCode       string  `json:"shd_ration_code"`
	ShdRationName       string  `json:"shd_ration_name"`
	ShdRationDate       string  `json:"shd_ration_date"`
	ShdRationRecordDate string  `json:"shd_ration_record_date"`
	ShdRationPayDate    string  `json:"shd_ration_pay_date"`
	ShdRationPrice      float64 `json:"shd_ration_price"`
	ShdRationRatio      float64 `json:"shd_ration_ratio"`
	ShdRationSize       float64 `json:"shd_ration_size"`
	ShdRationVol        float64 `json:"shd_ration_vol"`
	ShdRationNum        int     `json:"shd_ration_num"`
	ShdRationExcess     float64 `json:"shd_ration_excess"`
	OfflSize            float64 `json:"offl_size"`
	OfflDeposit         float64 `json:"offl_deposit"`
	OfflPchVol          float64 `json:"offl_pch_vol"`
	OfflPchNum          int     `json:"offl_pch_num"`
	OfflPchExcess       float64 `json:"offl_pch_excess"`
	OfflWinningRate     float64 `json:"offl_winning_rate"`
	LeadUnderwriter     string  `json:"lead_underwriter"`
	LeadUnderwriterVol  float64 `json:"lead_underwriter_vol"`
}

// ConvertibleBondIssuanceList is a list of cb_issue rows.
type ConvertibleBondIssuanceList []*ConvertibleBondIssuanceItem

// ConvertibleBondIssuance returns the issuance data of the convertible bonds.
//
// API: cb_issue, see https://tushare.pro/document/2?doc_id=186.
// The API requires 2000 points and returns at most 2000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *BondAPI) ConvertibleBondIssuance(ctx context.Context, params *ConvertibleBondIssuanceParams, opts ...*RequestOption) (ConvertibleBondIssuanceList, error) {
	if params == nil {
		params = &ConvertibleBondIssuanceParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: ConvertibleBondIssuanceAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(ConvertibleBondIssuanceList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
