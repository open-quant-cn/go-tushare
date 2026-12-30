package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the news response.
const (
	NewsFlashFieldDatetime = "datetime"
	NewsFlashFieldContent  = "content"
	NewsFlashFieldTitle    = "title"
	NewsFlashFieldChannels = "channels"
)

// Values accepted by the news API.
var (
	NewsFlashSrcs   = []NewsFlashSrc{NewsFlashSrcSina, NewsFlashSrcWallstreetcn, NewsFlashSrc10JQKA, NewsFlashSrcEastmoney, NewsFlashSrcYuncaijing, NewsFlashSrcFenghuang, NewsFlashSrcJinrongjie, NewsFlashSrcCLS, NewsFlashSrcYicai}
	NewsFlashFields = []string{
		NewsFlashFieldDatetime,
		NewsFlashFieldContent,
		NewsFlashFieldTitle,
		NewsFlashFieldChannels,
	}
)

// NewsFlashAPIName is the name of the news API, it also keys the
// rate limit declared by the API in apiRateLimits.
const NewsFlashAPIName = "news"

// NewsFlashSrc is the source of a news flash.
type NewsFlashSrc string

// Values accepted by NewsFlashSrc.
const (
	// NewsFlashSrcSina is Sina Finance.
	NewsFlashSrcSina NewsFlashSrc = "sina"
	// NewsFlashSrcWallstreetcn is Wallstreetcn.
	NewsFlashSrcWallstreetcn NewsFlashSrc = "wallstreetcn"
	// NewsFlashSrc10JQKA is Tonghuashun.
	NewsFlashSrc10JQKA NewsFlashSrc = "10jqka"
	// NewsFlashSrcEastmoney is East Money.
	NewsFlashSrcEastmoney NewsFlashSrc = "eastmoney"
	// NewsFlashSrcYuncaijing is Yuncaijing.
	NewsFlashSrcYuncaijing NewsFlashSrc = "yuncaijing"
	// NewsFlashSrcFenghuang is Fenghuang News.
	NewsFlashSrcFenghuang NewsFlashSrc = "fenghuang"
	// NewsFlashSrcJinrongjie is Jinrongjie.
	NewsFlashSrcJinrongjie NewsFlashSrc = "jinrongjie"
	// NewsFlashSrcCLS is Cailianpress.
	NewsFlashSrcCLS NewsFlashSrc = "cls"
	// NewsFlashSrcYicai is Yicai.
	NewsFlashSrcYicai NewsFlashSrc = "yicai"
)

// NewsFlashParams holds the input parameters of the news API. StartDate,
// EndDate and Src are required.
type NewsFlashParams struct {
	// StartDate is the first moment of the range, formatted as YYYY-MM-DD
	// HH:MM:SS.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last moment of the range, formatted as YYYY-MM-DD HH:MM:SS.
	EndDate string `json:"end_date,omitempty"`
	// Src is the source of the news.
	Src NewsFlashSrc `json:"src,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *NewsFlashParams) validate() error {
	if p.StartDate == "" {
		return fmt.Errorf("news: start_date is required")
	}
	if err := validateDateTime(NewsFlashAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if p.EndDate == "" {
		return fmt.Errorf("news: end_date is required")
	}
	if err := validateDateTime(NewsFlashAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if p.Src == "" {
		return fmt.Errorf("news: src is required")
	}
	if !slices.Contains(NewsFlashSrcs, p.Src) {
		return fmt.Errorf("news: invalid src %q", p.Src)
	}
	for _, field := range p.Fields {
		if !slices.Contains(NewsFlashFields, field) {
			return fmt.Errorf("news: unknown field %q", field)
		}
	}

	return nil
}

// NewsFlashItem is one row of the news response.
type NewsFlashItem struct {
	Datetime string `json:"datetime"`
	Content  string `json:"content"`
	Title    string `json:"title"`
	Channels string `json:"channels"`
}

// NewsFlashList is a list of news rows.
type NewsFlashList []*NewsFlashItem

// NewsFlash returns the short news of the mainstream financial websites.
//
// API: news, see https://tushare.pro/document/2?doc_id=143.
// The API requires a separately granted permission and returns at most 1500
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *CorpusAPI) NewsFlash(ctx context.Context, params *NewsFlashParams, opts ...*RequestOption) (NewsFlashList, error) {
	if params == nil {
		params = &NewsFlashParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: NewsFlashAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(NewsFlashList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
