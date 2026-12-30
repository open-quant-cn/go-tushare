package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the cctv_news response.
const (
	CCTVNewsTranscriptFieldDate    = "date"
	CCTVNewsTranscriptFieldTitle   = "title"
	CCTVNewsTranscriptFieldContent = "content"
)

// Values accepted by the cctv_news API.
var (
	cctvNewsTranscriptFields = []string{
		CCTVNewsTranscriptFieldDate,
		CCTVNewsTranscriptFieldTitle,
		CCTVNewsTranscriptFieldContent,
	}
)

// cctvNewsTranscriptAPIName is the name of the cctv_news API, it also keys the
// rate limit declared by the API in apiRateLimits.
const cctvNewsTranscriptAPIName = "cctv_news"

// CCTVNewsTranscriptParams holds the input parameters of the cctv_news API.
// Date is required.
type CCTVNewsTranscriptParams struct {
	// Date is the day of the transcript, formatted as YYYYMMDD.
	Date string `json:"date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *CCTVNewsTranscriptParams) validate() error {
	if p.Date == "" {
		return fmt.Errorf("cctv_news: date is required")
	}
	if err := validateDate(cctvNewsTranscriptAPIName, "date", p.Date); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(cctvNewsTranscriptFields, field) {
			return fmt.Errorf("cctv_news: unknown field %q", field)
		}
	}

	return nil
}

// CCTVNewsTranscriptItem is one row of the cctv_news response.
type CCTVNewsTranscriptItem struct {
	Date    string `json:"date"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

// CCTVNewsTranscriptList is a list of cctv_news rows.
type CCTVNewsTranscriptList []*CCTVNewsTranscriptItem

// CCTVNewsTranscript returns the transcripts of the CCTV news broadcast.
//
// API: cctv_news, see https://tushare.pro/document/2?doc_id=154.
// The API requires a separately granted permission and documents no row
// limit. It documents no limit and offset, so the request is not paginated.
// It documents no frequency limit, so it falls back to the base rate limit of
// the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *CorpusAPI) CCTVNewsTranscript(ctx context.Context, params *CCTVNewsTranscriptParams, opts ...*RequestOption) (CCTVNewsTranscriptList, error) {
	if params == nil {
		params = &CCTVNewsTranscriptParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: cctvNewsTranscriptAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(CCTVNewsTranscriptList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
