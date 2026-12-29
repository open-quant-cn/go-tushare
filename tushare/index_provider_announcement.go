package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the idx_anns response.
const (
	IndexProviderAnnouncementFieldAnnDate = "ann_date"
	IndexProviderAnnouncementFieldTitle   = "title"
	IndexProviderAnnouncementFieldUrl     = "url"
	IndexProviderAnnouncementFieldSource  = "source"
	IndexProviderAnnouncementFieldType    = "type"
)

// Values accepted by the idx_anns API.
var indexProviderAnnouncementFields = []string{
	IndexProviderAnnouncementFieldAnnDate,
	IndexProviderAnnouncementFieldTitle,
	IndexProviderAnnouncementFieldUrl,
	IndexProviderAnnouncementFieldSource,
	IndexProviderAnnouncementFieldType,
}

// indexProviderAnnouncementAPIName is the name of the idx_anns API, it also keys the
// rate limit declared by the API in apiRateLimits.
const indexProviderAnnouncementAPIName = "idx_anns"

// IndexProviderAnnouncementSrc is the index provider that published an announcement.
type IndexProviderAnnouncementSrc string

// Values accepted by IndexProviderAnnouncementSrc.
const (
	IndexProviderAnnouncementSrcCSI IndexProviderAnnouncementSrc = "中证指数"
	IndexProviderAnnouncementSrcCNI IndexProviderAnnouncementSrc = "国证指数"
	IndexProviderAnnouncementSrcHSI IndexProviderAnnouncementSrc = "恒生指数"
	IndexProviderAnnouncementSrcCHC IndexProviderAnnouncementSrc = "华证指数"
)

// indexProviderAnnouncementSrcs are the providers accepted by the idx_anns API.
var indexProviderAnnouncementSrcs = []IndexProviderAnnouncementSrc{
	IndexProviderAnnouncementSrcCSI,
	IndexProviderAnnouncementSrcCNI,
	IndexProviderAnnouncementSrcHSI,
	IndexProviderAnnouncementSrcCHC,
}

// IndexProviderAnnouncementParams holds the input parameters of the idx_anns API.
// Every parameter is optional.
type IndexProviderAnnouncementParams struct {
	// AnnDate is the day of the announcement, formatted as YYYYMMDD.
	AnnDate string `json:"ann_date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Src selects the index provider that published the announcements.
	Src IndexProviderAnnouncementSrc `json:"src,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *IndexProviderAnnouncementParams) validate() error {
	if err := validateDate(indexProviderAnnouncementAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDate(indexProviderAnnouncementAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(indexProviderAnnouncementAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if p.Src != "" && !slices.Contains(indexProviderAnnouncementSrcs, p.Src) {
		return fmt.Errorf("idx_anns: invalid src %q", p.Src)
	}
	for _, field := range p.Fields {
		if !slices.Contains(indexProviderAnnouncementFields, field) {
			return fmt.Errorf("idx_anns: unknown field %q", field)
		}
	}

	return nil
}

// IndexProviderAnnouncementItem is one row of the idx_anns response.
type IndexProviderAnnouncementItem struct {
	AnnDate string `json:"ann_date"`
	Title   string `json:"title"`
	Url     string `json:"url"`
	Source  string `json:"source"`
	Type    string `json:"type"`
}

// IndexProviderAnnouncementList is a list of idx_anns rows.
type IndexProviderAnnouncementList []*IndexProviderAnnouncementItem

// ProviderAnnouncement returns the announcements published by the index
// providers, the data starts on 2018-06-01 and is updated every hour.
//
// API: idx_anns, see https://tushare.pro/document/2?doc_id=460.
// The API requires 6000 points, returns at most 1000 rows per request and
// allows 50 requests per minute and 1000 requests per day, declared in
// apiRateLimits. It documents no limit and offset, so the request is not
// paginated.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *IndexAPI) ProviderAnnouncement(ctx context.Context, params *IndexProviderAnnouncementParams, opts ...*RequestOption) (IndexProviderAnnouncementList, error) {
	if params == nil {
		params = &IndexProviderAnnouncementParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: indexProviderAnnouncementAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(IndexProviderAnnouncementList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
