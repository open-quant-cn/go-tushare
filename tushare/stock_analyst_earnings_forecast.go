package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the report_rc response.
const (
	StockAnalystEarningsForecastFieldTSCode      = "ts_code"
	StockAnalystEarningsForecastFieldName        = "name"
	StockAnalystEarningsForecastFieldReportDate  = "report_date"
	StockAnalystEarningsForecastFieldReportTitle = "report_title"
	StockAnalystEarningsForecastFieldReportType  = "report_type"
	StockAnalystEarningsForecastFieldClassify    = "classify"
	StockAnalystEarningsForecastFieldOrgName     = "org_name"
	StockAnalystEarningsForecastFieldAuthorName  = "author_name"
	StockAnalystEarningsForecastFieldQuarter     = "quarter"
	StockAnalystEarningsForecastFieldOpRt        = "op_rt"
	StockAnalystEarningsForecastFieldOpPr        = "op_pr"
	StockAnalystEarningsForecastFieldTp          = "tp"
	StockAnalystEarningsForecastFieldNp          = "np"
	StockAnalystEarningsForecastFieldEPS         = "eps"
	StockAnalystEarningsForecastFieldPE          = "pe"
	StockAnalystEarningsForecastFieldRd          = "rd"
	StockAnalystEarningsForecastFieldROE         = "roe"
	StockAnalystEarningsForecastFieldEVEBITDA    = "ev_ebitda"
	StockAnalystEarningsForecastFieldRating      = "rating"
	StockAnalystEarningsForecastFieldMaxPrice    = "max_price"
	StockAnalystEarningsForecastFieldMinPrice    = "min_price"
	StockAnalystEarningsForecastFieldImpDg       = "imp_dg"
	StockAnalystEarningsForecastFieldCreateTime  = "create_time"
)

// Values accepted by the report_rc API.
var stockAnalystEarningsForecastFields = []string{
	StockAnalystEarningsForecastFieldTSCode,
	StockAnalystEarningsForecastFieldName,
	StockAnalystEarningsForecastFieldReportDate,
	StockAnalystEarningsForecastFieldReportTitle,
	StockAnalystEarningsForecastFieldReportType,
	StockAnalystEarningsForecastFieldClassify,
	StockAnalystEarningsForecastFieldOrgName,
	StockAnalystEarningsForecastFieldAuthorName,
	StockAnalystEarningsForecastFieldQuarter,
	StockAnalystEarningsForecastFieldOpRt,
	StockAnalystEarningsForecastFieldOpPr,
	StockAnalystEarningsForecastFieldTp,
	StockAnalystEarningsForecastFieldNp,
	StockAnalystEarningsForecastFieldEPS,
	StockAnalystEarningsForecastFieldPE,
	StockAnalystEarningsForecastFieldRd,
	StockAnalystEarningsForecastFieldROE,
	StockAnalystEarningsForecastFieldEVEBITDA,
	StockAnalystEarningsForecastFieldRating,
	StockAnalystEarningsForecastFieldMaxPrice,
	StockAnalystEarningsForecastFieldMinPrice,
	StockAnalystEarningsForecastFieldImpDg,
	StockAnalystEarningsForecastFieldCreateTime,
}

// stockAnalystEarningsForecastAPIName is the name of the report_rc API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockAnalystEarningsForecastAPIName = "report_rc"

// stockAnalystEarningsForecastPageSize is the number of rows of a page, the API returns at most
// 3000 rows per call.
const stockAnalystEarningsForecastPageSize = 3000

// StockAnalystEarningsForecastParams holds the input parameters of the report_rc API.
// Every parameter is optional.
type StockAnalystEarningsForecastParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// ReportDate is the date of the report, formatted as YYYYMMDD.
	ReportDate string `json:"report_date,omitempty"`
	// StartDate is the first report date of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last report date of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockAnalystEarningsForecastParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("report_rc: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(stockAnalystEarningsForecastAPIName, "report_date", p.ReportDate); err != nil {
		return err
	}
	if err := validateDate(stockAnalystEarningsForecastAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockAnalystEarningsForecastAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockAnalystEarningsForecastFields, field) {
			return fmt.Errorf("report_rc: unknown field %q", field)
		}
	}

	return nil
}

// StockAnalystEarningsForecastItem is one row of the report_rc response.
type StockAnalystEarningsForecastItem struct {
	TSCode      string  `json:"ts_code"`
	Name        string  `json:"name"`
	ReportDate  string  `json:"report_date"`
	ReportTitle string  `json:"report_title"`
	ReportType  string  `json:"report_type"`
	Classify    string  `json:"classify"`
	OrgName     string  `json:"org_name"`
	AuthorName  string  `json:"author_name"`
	Quarter     string  `json:"quarter"`
	OpRt        float64 `json:"op_rt"`
	OpPr        float64 `json:"op_pr"`
	Tp          float64 `json:"tp"`
	Np          float64 `json:"np"`
	EPS         float64 `json:"eps"`
	PE          float64 `json:"pe"`
	Rd          float64 `json:"rd"`
	ROE         float64 `json:"roe"`
	EVEBITDA    float64 `json:"ev_ebitda"`
	Rating      string  `json:"rating"`
	MaxPrice    float64 `json:"max_price"`
	MinPrice    float64 `json:"min_price"`
	ImpDg       string  `json:"imp_dg"`
	CreateTime  string  `json:"create_time"`
}

// StockAnalystEarningsForecastList is a list of report_rc rows.
type StockAnalystEarningsForecastList []*StockAnalystEarningsForecastItem

// stockAnalystEarningsForecastRequestParams are the params of a report_rc page.
type stockAnalystEarningsForecastRequestParams struct {
	*StockAnalystEarningsForecastParams
	page
}

// AnalystEarningsForecast returns the earnings forecasts of the brokers,
// the data starts in 2010 and is updated twice on every trading day, at
// 21:15 and at 9:15 on the next day.
//
// API: report_rc, see https://tushare.pro/document/2?doc_id=292.
// The API can be tried with 2000 points, which allows 10 requests per day,
// the full access requires 8000 points, which allows 100000 requests per
// day, and 10000 points remove the limit on the total, every tier is
// declared in apiRateLimits and WithPoints selects the tier of the account.
// It returns at most 3000 rows per request and supports paging, the request
// is paginated with 3000 rows per page. It documents no requests per minute,
// so every page falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) AnalystEarningsForecast(ctx context.Context, params *StockAnalystEarningsForecastParams, opts ...*RequestOption) (StockAnalystEarningsForecastList, error) {
	if params == nil {
		params = &StockAnalystEarningsForecastParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName:  stockAnalystEarningsForecastAPIName,
		Params:   &stockAnalystEarningsForecastRequestParams{StockAnalystEarningsForecastParams: params},
		Fields:   strings.Join(params.Fields, ","),
		Paginate: true,
		PageSize: stockAnalystEarningsForecastPageSize,
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockAnalystEarningsForecastList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
