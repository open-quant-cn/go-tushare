package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the major_news response.
const (
	NewsArticleFieldTitle   = "title"
	NewsArticleFieldContent = "content"
	NewsArticleFieldPubTime = "pub_time"
	NewsArticleFieldSrc     = "src"
)

// Values accepted by the major_news API.
var (
	newsArticleSrcs   = []NewsArticleSrc{NewsArticleSrcXinhua, NewsArticleSrcFenghuang, NewsArticleSrcTonghuashun, NewsArticleSrcSina, NewsArticleSrcWallstreetcn, NewsArticleSrcZhongzheng, NewsArticleSrcCaixin, NewsArticleSrcYicai, NewsArticleSrcCailian}
	newsArticleFields = []string{
		NewsArticleFieldTitle,
		NewsArticleFieldContent,
		NewsArticleFieldPubTime,
		NewsArticleFieldSrc,
	}
)

// newsArticleAPIName is the name of the major_news API, it also keys the
// rate limit declared by the API in apiRateLimits.
const newsArticleAPIName = "major_news"

// NewsArticleSrc is the source of a news article.
type NewsArticleSrc string

// Values accepted by NewsArticleSrc.
const (
	// NewsArticleSrcXinhua is Xinhua Net.
	NewsArticleSrcXinhua NewsArticleSrc = "新华网"
	// NewsArticleSrcFenghuang is Fenghuang Finance.
	NewsArticleSrcFenghuang NewsArticleSrc = "凤凰财经"
	// NewsArticleSrcTonghuashun is Tonghuashun.
	NewsArticleSrcTonghuashun NewsArticleSrc = "同花顺"
	// NewsArticleSrcSina is Sina Finance.
	NewsArticleSrcSina NewsArticleSrc = "新浪财经"
	// NewsArticleSrcWallstreetcn is Wallstreetcn.
	NewsArticleSrcWallstreetcn NewsArticleSrc = "华尔街见闻"
	// NewsArticleSrcZhongzheng is China Securities Journal.
	NewsArticleSrcZhongzheng NewsArticleSrc = "中证网"
	// NewsArticleSrcCaixin is Caixin.
	NewsArticleSrcCaixin NewsArticleSrc = "财新网"
	// NewsArticleSrcYicai is Yicai.
	NewsArticleSrcYicai NewsArticleSrc = "第一财经"
	// NewsArticleSrcCailian is Cailianpress.
	NewsArticleSrcCailian NewsArticleSrc = "财联社"
)

// NewsArticleParams holds the input parameters of the major_news API. Every
// parameter is optional.
type NewsArticleParams struct {
	// Src is the source of the articles.
	Src NewsArticleSrc `json:"src,omitempty"`
	// StartDate is the first publication moment of the range, formatted as
	// YYYY-MM-DD HH:MM:SS.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last publication moment of the range, formatted as
	// YYYY-MM-DD HH:MM:SS.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *NewsArticleParams) validate() error {
	if p.Src != "" && !slices.Contains(newsArticleSrcs, p.Src) {
		return fmt.Errorf("major_news: invalid src %q", p.Src)
	}
	for _, field := range p.Fields {
		if !slices.Contains(newsArticleFields, field) {
			return fmt.Errorf("major_news: unknown field %q", field)
		}
	}

	return nil
}

// NewsArticleItem is one row of the major_news response.
type NewsArticleItem struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	PubTime string `json:"pub_time"`
	Src     string `json:"src"`
}

// NewsArticleList is a list of major_news rows.
type NewsArticleList []*NewsArticleItem

// NewsArticle returns the long articles of the mainstream news websites.
//
// API: major_news, see https://tushare.pro/document/2?doc_id=195.
// The API requires a separately granted permission and returns at most 400
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The content field is not returned unless it is requested with Fields.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *CorpusAPI) NewsArticle(ctx context.Context, params *NewsArticleParams, opts ...*RequestOption) (NewsArticleList, error) {
	if params == nil {
		params = &NewsArticleParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: newsArticleAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(NewsArticleList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
