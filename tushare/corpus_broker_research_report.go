package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the research_report response.
const (
	BrokerResearchReportFieldTradeDate  = "trade_date"
	BrokerResearchReportFieldAbstr      = "abstr"
	BrokerResearchReportFieldTitle      = "title"
	BrokerResearchReportFieldReportType = "report_type"
	BrokerResearchReportFieldAuthor     = "author"
	BrokerResearchReportFieldName       = "name"
	BrokerResearchReportFieldTSCode     = "ts_code"
	BrokerResearchReportFieldInstCsname = "inst_csname"
	BrokerResearchReportFieldIndName    = "ind_name"
	BrokerResearchReportFieldUrl        = "url"
)

// Values accepted by the research_report API.
var (
	brokerResearchReportTypes  = []BrokerResearchReportType{BrokerResearchReportTypeStock, BrokerResearchReportTypeIndustry}
	brokerResearchReportFields = []string{
		BrokerResearchReportFieldTradeDate,
		BrokerResearchReportFieldAbstr,
		BrokerResearchReportFieldTitle,
		BrokerResearchReportFieldReportType,
		BrokerResearchReportFieldAuthor,
		BrokerResearchReportFieldName,
		BrokerResearchReportFieldTSCode,
		BrokerResearchReportFieldInstCsname,
		BrokerResearchReportFieldIndName,
		BrokerResearchReportFieldUrl,
	}
)

// brokerResearchReportAPIName is the name of the research_report API, it also keys the
// rate limit declared by the API in apiRateLimits.
const brokerResearchReportAPIName = "research_report"

// BrokerResearchReportType is the type of a research report.
type BrokerResearchReportType string

// Values accepted by BrokerResearchReportType.
const (
	// BrokerResearchReportTypeStock is the report of a single stock.
	BrokerResearchReportTypeStock BrokerResearchReportType = "个股研报"
	// BrokerResearchReportTypeIndustry is the report of an industry.
	BrokerResearchReportTypeIndustry BrokerResearchReportType = "行业研报"
)

// BrokerResearchReportParams holds the input parameters of the
// research_report API. Every parameter is optional.
type BrokerResearchReportParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// ReportType selects the type of the reports.
	ReportType BrokerResearchReportType `json:"report_type,omitempty"`
	// TSCode is the TS stock code.
	TSCode string `json:"ts_code,omitempty"`
	// InstCsname is the short name of the broker.
	InstCsname string `json:"inst_csname,omitempty"`
	// IndName is the name of the industry.
	IndName string `json:"ind_name,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *BrokerResearchReportParams) validate() error {
	if err := validateDate(brokerResearchReportAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(brokerResearchReportAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(brokerResearchReportAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if p.ReportType != "" && !slices.Contains(brokerResearchReportTypes, p.ReportType) {
		return fmt.Errorf("research_report: invalid report_type %q", p.ReportType)
	}
	for _, field := range p.Fields {
		if !slices.Contains(brokerResearchReportFields, field) {
			return fmt.Errorf("research_report: unknown field %q", field)
		}
	}

	return nil
}

// BrokerResearchReportItem is one row of the research_report response.
type BrokerResearchReportItem struct {
	TradeDate  string `json:"trade_date"`
	Abstr      string `json:"abstr"`
	Title      string `json:"title"`
	ReportType string `json:"report_type"`
	Author     string `json:"author"`
	Name       string `json:"name"`
	TSCode     string `json:"ts_code"`
	InstCsname string `json:"inst_csname"`
	IndName    string `json:"ind_name"`
	Url        string `json:"url"`
}

// BrokerResearchReportList is a list of research_report rows.
type BrokerResearchReportList []*BrokerResearchReportItem

// BrokerResearchReport returns the research reports of the brokers, the
// reports of a single stock and of an industry are available.
//
// API: research_report, see https://tushare.pro/document/2?doc_id=415.
// The API requires a separately granted permission and returns at most 1000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *CorpusAPI) BrokerResearchReport(ctx context.Context, params *BrokerResearchReportParams, opts ...*RequestOption) (BrokerResearchReportList, error) {
	if params == nil {
		params = &BrokerResearchReportParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: brokerResearchReportAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(BrokerResearchReportList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
