package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the anns_d response.
const (
	CompanyAnnouncementFieldAnnDate = "ann_date"
	CompanyAnnouncementFieldTSCode  = "ts_code"
	CompanyAnnouncementFieldName    = "name"
	CompanyAnnouncementFieldTitle   = "title"
	CompanyAnnouncementFieldUrl     = "url"
	CompanyAnnouncementFieldRecTime = "rec_time"
)

// Values accepted by the anns_d API.
var (
	CompanyAnnouncementFields = []string{
		CompanyAnnouncementFieldAnnDate,
		CompanyAnnouncementFieldTSCode,
		CompanyAnnouncementFieldName,
		CompanyAnnouncementFieldTitle,
		CompanyAnnouncementFieldUrl,
		CompanyAnnouncementFieldRecTime,
	}
)

// CompanyAnnouncementAPIName is the name of the anns_d API, it also keys the
// rate limit declared by the API in apiRateLimits.
const CompanyAnnouncementAPIName = "anns_d"

// CompanyAnnouncementParams holds the input parameters of the anns_d API.
// Every parameter is optional.
type CompanyAnnouncementParams struct {
	// TSCode is the TS stock code.
	TSCode string `json:"ts_code,omitempty"`
	// AnnDate is the announcement day, formatted as YYYYMMDD.
	AnnDate string `json:"ann_date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *CompanyAnnouncementParams) validate() error {
	if err := validateDate(CompanyAnnouncementAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDate(CompanyAnnouncementAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(CompanyAnnouncementAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(CompanyAnnouncementFields, field) {
			return fmt.Errorf("anns_d: unknown field %q", field)
		}
	}

	return nil
}

// CompanyAnnouncementItem is one row of the anns_d response.
type CompanyAnnouncementItem struct {
	AnnDate string `json:"ann_date"`
	TSCode  string `json:"ts_code"`
	Name    string `json:"name"`
	Title   string `json:"title"`
	Url     string `json:"url"`
	RecTime string `json:"rec_time"`
}

// CompanyAnnouncementList is a list of anns_d rows.
type CompanyAnnouncementList []*CompanyAnnouncementItem

// CompanyAnnouncement returns the announcements of the listed companies,
// including the download link of the PDF.
//
// API: anns_d, see https://tushare.pro/document/2?doc_id=176.
// The API requires a separately granted permission and returns at most 2000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *CorpusAPI) CompanyAnnouncement(ctx context.Context, params *CompanyAnnouncementParams, opts ...*RequestOption) (CompanyAnnouncementList, error) {
	if params == nil {
		params = &CompanyAnnouncementParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: CompanyAnnouncementAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(CompanyAnnouncementList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
