package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the npr response.
const (
	NationalPolicyFieldPubTime     = "pubtime"
	NationalPolicyFieldTitle       = "title"
	NationalPolicyFieldUrl         = "url"
	NationalPolicyFieldContentHtml = "content_html"
	NationalPolicyFieldPcode       = "pcode"
	NationalPolicyFieldPuborg      = "puborg"
	NationalPolicyFieldPtype       = "ptype"
)

// Values accepted by the npr API.
var (
	nationalPolicyFields = []string{
		NationalPolicyFieldPubTime,
		NationalPolicyFieldTitle,
		NationalPolicyFieldUrl,
		NationalPolicyFieldContentHtml,
		NationalPolicyFieldPcode,
		NationalPolicyFieldPuborg,
		NationalPolicyFieldPtype,
	}
)

// nationalPolicyAPIName is the name of the npr API, it also keys the
// rate limit declared by the API in apiRateLimits.
const nationalPolicyAPIName = "npr"

// NationalPolicyParams holds the input parameters of the npr API. Every
// parameter is optional.
type NationalPolicyParams struct {
	// Org is the full name of the publishing organization.
	Org string `json:"org,omitempty"`
	// StartDate is the first moment of the range, formatted as YYYY-MM-DD
	// HH:MM:SS.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last moment of the range, formatted as YYYY-MM-DD HH:MM:SS.
	EndDate string `json:"end_date,omitempty"`
	// Ptype is the topic of the policy.
	Ptype string `json:"ptype,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *NationalPolicyParams) validate() error {
	if err := validateDateTime(nationalPolicyAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDateTime(nationalPolicyAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(nationalPolicyFields, field) {
			return fmt.Errorf("npr: unknown field %q", field)
		}
	}

	return nil
}

// NationalPolicyItem is one row of the npr response.
type NationalPolicyItem struct {
	PubTime     string `json:"pubtime"`
	Title       string `json:"title"`
	Url         string `json:"url"`
	ContentHtml string `json:"content_html"`
	Pcode       string `json:"pcode"`
	Puborg      string `json:"puborg"`
	Ptype       string `json:"ptype"`
}

// NationalPolicyList is a list of npr rows.
type NationalPolicyList []*NationalPolicyItem

// NationalPolicy returns the laws, the regulations, the approvals and the
// notices disclosed by the state administrative organs.
//
// API: npr, see https://tushare.pro/document/2?doc_id=406.
// The API requires a separately granted permission and returns at most 500
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *CorpusAPI) NationalPolicy(ctx context.Context, params *NationalPolicyParams, opts ...*RequestOption) (NationalPolicyList, error) {
	if params == nil {
		params = &NationalPolicyParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: nationalPolicyAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(NationalPolicyList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
