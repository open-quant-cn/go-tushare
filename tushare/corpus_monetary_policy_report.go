package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the monetary_policy response.
const (
	MonetaryPolicyReportFieldPubDate     = "pub_date"
	MonetaryPolicyReportFieldTitle       = "title"
	MonetaryPolicyReportFieldUrl         = "url"
	MonetaryPolicyReportFieldPdfUrl      = "pdf_url"
	MonetaryPolicyReportFieldContentHtml = "content_html"
)

// Values accepted by the monetary_policy API.
var (
	monetaryPolicyReportFields = []string{
		MonetaryPolicyReportFieldPubDate,
		MonetaryPolicyReportFieldTitle,
		MonetaryPolicyReportFieldUrl,
		MonetaryPolicyReportFieldPdfUrl,
		MonetaryPolicyReportFieldContentHtml,
	}
)

// monetaryPolicyReportAPIName is the name of the monetary_policy API, it also keys the
// rate limit declared by the API in apiRateLimits.
const monetaryPolicyReportAPIName = "monetary_policy"

// MonetaryPolicyReportParams holds the input parameters of the
// monetary_policy API. Every parameter is optional.
type MonetaryPolicyReportParams struct {
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *MonetaryPolicyReportParams) validate() error {
	if err := validateDate(monetaryPolicyReportAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(monetaryPolicyReportAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(monetaryPolicyReportFields, field) {
			return fmt.Errorf("monetary_policy: unknown field %q", field)
		}
	}

	return nil
}

// MonetaryPolicyReportItem is one row of the monetary_policy response.
type MonetaryPolicyReportItem struct {
	PubDate     string `json:"pub_date"`
	Title       string `json:"title"`
	Url         string `json:"url"`
	PdfUrl      string `json:"pdf_url"`
	ContentHtml string `json:"content_html"`
}

// MonetaryPolicyReportList is a list of monetary_policy rows.
type MonetaryPolicyReportList []*MonetaryPolicyReportItem

// MonetaryPolicyReport returns the quarterly monetary policy reports of the
// People's Bank of China, including the link of the original PDF.
//
// API: monetary_policy, see https://tushare.pro/document/2?doc_id=465.
// The API requires a separately granted permission and returns at most 1000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *CorpusAPI) MonetaryPolicyReport(ctx context.Context, params *MonetaryPolicyReportParams, opts ...*RequestOption) (MonetaryPolicyReportList, error) {
	if params == nil {
		params = &MonetaryPolicyReportParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: monetaryPolicyReportAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(MonetaryPolicyReportList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
