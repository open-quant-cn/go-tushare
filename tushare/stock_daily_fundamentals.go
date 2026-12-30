package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the daily_basic response.
const (
	StockDailyFundamentalsFieldTSCode        = "ts_code"
	StockDailyFundamentalsFieldTradeDate     = "trade_date"
	StockDailyFundamentalsFieldClose         = "close"
	StockDailyFundamentalsFieldTurnoverRate  = "turnover_rate"
	StockDailyFundamentalsFieldTurnoverRateF = "turnover_rate_f"
	StockDailyFundamentalsFieldVolumeRatio   = "volume_ratio"
	StockDailyFundamentalsFieldPE            = "pe"
	StockDailyFundamentalsFieldPETTM         = "pe_ttm"
	StockDailyFundamentalsFieldPB            = "pb"
	StockDailyFundamentalsFieldPS            = "ps"
	StockDailyFundamentalsFieldPSTTM         = "ps_ttm"
	StockDailyFundamentalsFieldDVRatio       = "dv_ratio"
	StockDailyFundamentalsFieldDVTTM         = "dv_ttm"
	StockDailyFundamentalsFieldTotalShare    = "total_share"
	StockDailyFundamentalsFieldFloatShare    = "float_share"
	StockDailyFundamentalsFieldFreeShare     = "free_share"
	StockDailyFundamentalsFieldTotalMV       = "total_mv"
	StockDailyFundamentalsFieldCircMV        = "circ_mv"
	StockDailyFundamentalsFieldLimitStatus   = "limit_status"
)

// Values accepted by the daily_basic API.
var StockDailyFundamentalsFields = []string{
	StockDailyFundamentalsFieldTSCode,
	StockDailyFundamentalsFieldTradeDate,
	StockDailyFundamentalsFieldClose,
	StockDailyFundamentalsFieldTurnoverRate,
	StockDailyFundamentalsFieldTurnoverRateF,
	StockDailyFundamentalsFieldVolumeRatio,
	StockDailyFundamentalsFieldPE,
	StockDailyFundamentalsFieldPETTM,
	StockDailyFundamentalsFieldPB,
	StockDailyFundamentalsFieldPS,
	StockDailyFundamentalsFieldPSTTM,
	StockDailyFundamentalsFieldDVRatio,
	StockDailyFundamentalsFieldDVTTM,
	StockDailyFundamentalsFieldTotalShare,
	StockDailyFundamentalsFieldFloatShare,
	StockDailyFundamentalsFieldFreeShare,
	StockDailyFundamentalsFieldTotalMV,
	StockDailyFundamentalsFieldCircMV,
	StockDailyFundamentalsFieldLimitStatus,
}

// StockDailyFundamentalsAPIName is the name of the daily_basic API, it also
// keys the rate limit declared by the API in apiRateLimits.
const StockDailyFundamentalsAPIName = "daily_basic"

// StockDailyFundamentalsParams holds the input parameters of the daily_basic
// API. One of TSCode and TradeDate is required.
type StockDailyFundamentalsParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockDailyFundamentalsParams) validate() error {
	if p.TSCode == "" && p.TradeDate == "" {
		return fmt.Errorf("daily_basic: ts_code or trade_date is required")
	}
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("daily_basic: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(StockDailyFundamentalsAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(StockDailyFundamentalsAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockDailyFundamentalsAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockDailyFundamentalsFields, field) {
			return fmt.Errorf("daily_basic: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyFundamentalsItem is one row of the daily_basic response.
type StockDailyFundamentalsItem struct {
	TSCode        string  `json:"ts_code"`
	TradeDate     string  `json:"trade_date"`
	Close         float64 `json:"close"`
	TurnoverRate  float64 `json:"turnover_rate"`
	TurnoverRateF float64 `json:"turnover_rate_f"`
	VolumeRatio   float64 `json:"volume_ratio"`
	PE            float64 `json:"pe"`
	PETTM         float64 `json:"pe_ttm"`
	PB            float64 `json:"pb"`
	PS            float64 `json:"ps"`
	PSTTM         float64 `json:"ps_ttm"`
	DVRatio       float64 `json:"dv_ratio"`
	DVTTM         float64 `json:"dv_ttm"`
	TotalShare    float64 `json:"total_share"`
	FloatShare    float64 `json:"float_share"`
	FreeShare     float64 `json:"free_share"`
	TotalMV       float64 `json:"total_mv"`
	CircMV        float64 `json:"circ_mv"`
	LimitStatus   int     `json:"limit_status"`
}

// StockDailyFundamentalsList is a list of daily_basic rows.
type StockDailyFundamentalsList []*StockDailyFundamentalsItem

// DailyFundamentals returns the daily fundamental indicators of the stocks,
// the valuation, the turnover and the share capital of every stock. The
// parameters select the stocks and the trading days to fetch, one of ts_code
// and trade_date is required.
//
// API: daily_basic, see https://tushare.pro/document/2?doc_id=32.
// The API requires 2000 points and returns at most 6000 rows per call. It
// documents no limit and offset, so the request is not paginated: the whole
// history is fetched by calling it once per trade_date. It documents no
// frequency limit and falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyFundamentals(ctx context.Context, params *StockDailyFundamentalsParams, opts ...*RequestOption) (StockDailyFundamentalsList, error) {
	if params == nil {
		params = &StockDailyFundamentalsParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockDailyFundamentalsAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyFundamentalsList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
