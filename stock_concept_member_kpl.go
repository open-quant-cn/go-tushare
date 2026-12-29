package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the kpl_concept_cons response.
const (
	StockConceptMemberKPLFieldTSCode    = "ts_code"
	StockConceptMemberKPLFieldName      = "name"
	StockConceptMemberKPLFieldConName   = "con_name"
	StockConceptMemberKPLFieldConCode   = "con_code"
	StockConceptMemberKPLFieldTradeDate = "trade_date"
	StockConceptMemberKPLFieldDesc      = "desc"
	StockConceptMemberKPLFieldHotNum    = "hot_num"
)

// Values accepted by the kpl_concept_cons API.
var stockConceptMemberKPLFields = []string{
	StockConceptMemberKPLFieldTSCode,
	StockConceptMemberKPLFieldName,
	StockConceptMemberKPLFieldConName,
	StockConceptMemberKPLFieldConCode,
	StockConceptMemberKPLFieldTradeDate,
	StockConceptMemberKPLFieldDesc,
	StockConceptMemberKPLFieldHotNum,
}

// stockConceptMemberKPLAPIName is the name of the kpl_concept_cons API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockConceptMemberKPLAPIName = "kpl_concept_cons"

// StockConceptMemberKPLParams holds the input parameters of the kpl_concept_cons API.
// Every parameter is optional.
type StockConceptMemberKPLParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// TSCode is the code of the theme, the API documents the xxxxxx.KP format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// ConCode is the TS stock code of a member of the theme.
	ConCode string `json:"con_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockConceptMemberKPLParams) validate() error {
	if err := validateDate(stockConceptMemberKPLAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if p.ConCode != "" && !tsCodePattern.MatchString(p.ConCode) {
		return fmt.Errorf("kpl_concept_cons: invalid con_code %q", p.ConCode)
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockConceptMemberKPLFields, field) {
			return fmt.Errorf("kpl_concept_cons: unknown field %q", field)
		}
	}

	return nil
}

// StockConceptMemberKPLItem is one row of the kpl_concept_cons response.
type StockConceptMemberKPLItem struct {
	TSCode    string `json:"ts_code"`
	Name      string `json:"name"`
	ConName   string `json:"con_name"`
	ConCode   string `json:"con_code"`
	TradeDate string `json:"trade_date"`
	Desc      string `json:"desc"`
	HotNum    int    `json:"hot_num"`
}

// StockConceptMemberKPLList is a list of kpl_concept_cons rows.
type StockConceptMemberKPLList []*StockConceptMemberKPLItem

// ConceptMemberKPL returns the members of the themes of the KPL data.
//
// API: kpl_concept_cons, see https://tushare.pro/document/2?doc_id=351.
// The API requires 5000 points and returns at most 3000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) ConceptMemberKPL(ctx context.Context, params *StockConceptMemberKPLParams, opts ...*RequestOption) (StockConceptMemberKPLList, error) {
	if params == nil {
		params = &StockConceptMemberKPLParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockConceptMemberKPLAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockConceptMemberKPLList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
