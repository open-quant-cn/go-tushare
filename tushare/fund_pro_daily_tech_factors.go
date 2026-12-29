package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fund_factor_pro response.
const (
	FundProDailyTechFactorsFieldTSCode         = "ts_code"
	FundProDailyTechFactorsFieldTradeDate      = "trade_date"
	FundProDailyTechFactorsFieldTradeDateDoris = "trade_date_doris"
	FundProDailyTechFactorsFieldOpen           = "open"
	FundProDailyTechFactorsFieldHigh           = "high"
	FundProDailyTechFactorsFieldLow            = "low"
	FundProDailyTechFactorsFieldClose          = "close"
	FundProDailyTechFactorsFieldPreClose       = "pre_close"
	FundProDailyTechFactorsFieldChange         = "change"
	FundProDailyTechFactorsFieldPctChange      = "pct_change"
	FundProDailyTechFactorsFieldVol            = "vol"
	FundProDailyTechFactorsFieldAmount         = "amount"
	FundProDailyTechFactorsFieldAsiBfq         = "asi_bfq"
	FundProDailyTechFactorsFieldAsitBfq        = "asit_bfq"
	FundProDailyTechFactorsFieldAtrBfq         = "atr_bfq"
	FundProDailyTechFactorsFieldBbiBfq         = "bbi_bfq"
	FundProDailyTechFactorsFieldBias1Bfq       = "bias1_bfq"
	FundProDailyTechFactorsFieldBias2Bfq       = "bias2_bfq"
	FundProDailyTechFactorsFieldBias3Bfq       = "bias3_bfq"
	FundProDailyTechFactorsFieldBollLowerBfq   = "boll_lower_bfq"
	FundProDailyTechFactorsFieldBollMidBfq     = "boll_mid_bfq"
	FundProDailyTechFactorsFieldBollUpperBfq   = "boll_upper_bfq"
	FundProDailyTechFactorsFieldBrarArBfq      = "brar_ar_bfq"
	FundProDailyTechFactorsFieldBrarBrBfq      = "brar_br_bfq"
	FundProDailyTechFactorsFieldCciBfq         = "cci_bfq"
	FundProDailyTechFactorsFieldCrBfq          = "cr_bfq"
	FundProDailyTechFactorsFieldDfmaDifBfq     = "dfma_dif_bfq"
	FundProDailyTechFactorsFieldDfmaDifmaBfq   = "dfma_difma_bfq"
	FundProDailyTechFactorsFieldDmiAdxBfq      = "dmi_adx_bfq"
	FundProDailyTechFactorsFieldDmiAdxrBfq     = "dmi_adxr_bfq"
	FundProDailyTechFactorsFieldDmiMdiBfq      = "dmi_mdi_bfq"
	FundProDailyTechFactorsFieldDmiPdiBfq      = "dmi_pdi_bfq"
	FundProDailyTechFactorsFieldDowndays       = "downdays"
	FundProDailyTechFactorsFieldUpdays         = "updays"
	FundProDailyTechFactorsFieldDpoBfq         = "dpo_bfq"
	FundProDailyTechFactorsFieldMadpoBfq       = "madpo_bfq"
	FundProDailyTechFactorsFieldEmaBfq10       = "ema_bfq_10"
	FundProDailyTechFactorsFieldEmaBfq20       = "ema_bfq_20"
	FundProDailyTechFactorsFieldEmaBfq250      = "ema_bfq_250"
	FundProDailyTechFactorsFieldEmaBfq30       = "ema_bfq_30"
	FundProDailyTechFactorsFieldEmaBfq5        = "ema_bfq_5"
	FundProDailyTechFactorsFieldEmaBfq60       = "ema_bfq_60"
	FundProDailyTechFactorsFieldEmaBfq90       = "ema_bfq_90"
	FundProDailyTechFactorsFieldEmvBfq         = "emv_bfq"
	FundProDailyTechFactorsFieldMaemvBfq       = "maemv_bfq"
	FundProDailyTechFactorsFieldExpma12Bfq     = "expma_12_bfq"
	FundProDailyTechFactorsFieldExpma50Bfq     = "expma_50_bfq"
	FundProDailyTechFactorsFieldKdjBfq         = "kdj_bfq"
	FundProDailyTechFactorsFieldKdjDBfq        = "kdj_d_bfq"
	FundProDailyTechFactorsFieldKdjKBfq        = "kdj_k_bfq"
	FundProDailyTechFactorsFieldKtnDownBfq     = "ktn_down_bfq"
	FundProDailyTechFactorsFieldKtnMidBfq      = "ktn_mid_bfq"
	FundProDailyTechFactorsFieldKtnUpperBfq    = "ktn_upper_bfq"
	FundProDailyTechFactorsFieldLowdays        = "lowdays"
	FundProDailyTechFactorsFieldTopdays        = "topdays"
	FundProDailyTechFactorsFieldMaBfq10        = "ma_bfq_10"
	FundProDailyTechFactorsFieldMaBfq20        = "ma_bfq_20"
	FundProDailyTechFactorsFieldMaBfq250       = "ma_bfq_250"
	FundProDailyTechFactorsFieldMaBfq30        = "ma_bfq_30"
	FundProDailyTechFactorsFieldMaBfq5         = "ma_bfq_5"
	FundProDailyTechFactorsFieldMaBfq60        = "ma_bfq_60"
	FundProDailyTechFactorsFieldMaBfq90        = "ma_bfq_90"
	FundProDailyTechFactorsFieldMacdBfq        = "macd_bfq"
	FundProDailyTechFactorsFieldMacdDeaBfq     = "macd_dea_bfq"
	FundProDailyTechFactorsFieldMacdDifBfq     = "macd_dif_bfq"
	FundProDailyTechFactorsFieldMassBfq        = "mass_bfq"
	FundProDailyTechFactorsFieldMaMassBfq      = "ma_mass_bfq"
	FundProDailyTechFactorsFieldMfiBfq         = "mfi_bfq"
	FundProDailyTechFactorsFieldMtmBfq         = "mtm_bfq"
	FundProDailyTechFactorsFieldMtmmaBfq       = "mtmma_bfq"
	FundProDailyTechFactorsFieldObvBfq         = "obv_bfq"
	FundProDailyTechFactorsFieldPsyBfq         = "psy_bfq"
	FundProDailyTechFactorsFieldPsymaBfq       = "psyma_bfq"
	FundProDailyTechFactorsFieldRocBfq         = "roc_bfq"
	FundProDailyTechFactorsFieldMarocBfq       = "maroc_bfq"
	FundProDailyTechFactorsFieldRsiBfq12       = "rsi_bfq_12"
	FundProDailyTechFactorsFieldRsiBfq24       = "rsi_bfq_24"
	FundProDailyTechFactorsFieldRsiBfq6        = "rsi_bfq_6"
	FundProDailyTechFactorsFieldTaqDownBfq     = "taq_down_bfq"
	FundProDailyTechFactorsFieldTaqMidBfq      = "taq_mid_bfq"
	FundProDailyTechFactorsFieldTaqUpBfq       = "taq_up_bfq"
	FundProDailyTechFactorsFieldTrixBfq        = "trix_bfq"
	FundProDailyTechFactorsFieldTrmaBfq        = "trma_bfq"
	FundProDailyTechFactorsFieldVrBfq          = "vr_bfq"
	FundProDailyTechFactorsFieldWrBfq          = "wr_bfq"
	FundProDailyTechFactorsFieldWr1Bfq         = "wr1_bfq"
	FundProDailyTechFactorsFieldXsiiTd1Bfq     = "xsii_td1_bfq"
	FundProDailyTechFactorsFieldXsiiTd2Bfq     = "xsii_td2_bfq"
	FundProDailyTechFactorsFieldXsiiTd3Bfq     = "xsii_td3_bfq"
	FundProDailyTechFactorsFieldXsiiTd4Bfq     = "xsii_td4_bfq"
)

// Values accepted by the fund_factor_pro API.
var fundProDailyTechFactorsFields = []string{
	FundProDailyTechFactorsFieldTSCode,
	FundProDailyTechFactorsFieldTradeDate,
	FundProDailyTechFactorsFieldTradeDateDoris,
	FundProDailyTechFactorsFieldOpen,
	FundProDailyTechFactorsFieldHigh,
	FundProDailyTechFactorsFieldLow,
	FundProDailyTechFactorsFieldClose,
	FundProDailyTechFactorsFieldPreClose,
	FundProDailyTechFactorsFieldChange,
	FundProDailyTechFactorsFieldPctChange,
	FundProDailyTechFactorsFieldVol,
	FundProDailyTechFactorsFieldAmount,
	FundProDailyTechFactorsFieldAsiBfq,
	FundProDailyTechFactorsFieldAsitBfq,
	FundProDailyTechFactorsFieldAtrBfq,
	FundProDailyTechFactorsFieldBbiBfq,
	FundProDailyTechFactorsFieldBias1Bfq,
	FundProDailyTechFactorsFieldBias2Bfq,
	FundProDailyTechFactorsFieldBias3Bfq,
	FundProDailyTechFactorsFieldBollLowerBfq,
	FundProDailyTechFactorsFieldBollMidBfq,
	FundProDailyTechFactorsFieldBollUpperBfq,
	FundProDailyTechFactorsFieldBrarArBfq,
	FundProDailyTechFactorsFieldBrarBrBfq,
	FundProDailyTechFactorsFieldCciBfq,
	FundProDailyTechFactorsFieldCrBfq,
	FundProDailyTechFactorsFieldDfmaDifBfq,
	FundProDailyTechFactorsFieldDfmaDifmaBfq,
	FundProDailyTechFactorsFieldDmiAdxBfq,
	FundProDailyTechFactorsFieldDmiAdxrBfq,
	FundProDailyTechFactorsFieldDmiMdiBfq,
	FundProDailyTechFactorsFieldDmiPdiBfq,
	FundProDailyTechFactorsFieldDowndays,
	FundProDailyTechFactorsFieldUpdays,
	FundProDailyTechFactorsFieldDpoBfq,
	FundProDailyTechFactorsFieldMadpoBfq,
	FundProDailyTechFactorsFieldEmaBfq10,
	FundProDailyTechFactorsFieldEmaBfq20,
	FundProDailyTechFactorsFieldEmaBfq250,
	FundProDailyTechFactorsFieldEmaBfq30,
	FundProDailyTechFactorsFieldEmaBfq5,
	FundProDailyTechFactorsFieldEmaBfq60,
	FundProDailyTechFactorsFieldEmaBfq90,
	FundProDailyTechFactorsFieldEmvBfq,
	FundProDailyTechFactorsFieldMaemvBfq,
	FundProDailyTechFactorsFieldExpma12Bfq,
	FundProDailyTechFactorsFieldExpma50Bfq,
	FundProDailyTechFactorsFieldKdjBfq,
	FundProDailyTechFactorsFieldKdjDBfq,
	FundProDailyTechFactorsFieldKdjKBfq,
	FundProDailyTechFactorsFieldKtnDownBfq,
	FundProDailyTechFactorsFieldKtnMidBfq,
	FundProDailyTechFactorsFieldKtnUpperBfq,
	FundProDailyTechFactorsFieldLowdays,
	FundProDailyTechFactorsFieldTopdays,
	FundProDailyTechFactorsFieldMaBfq10,
	FundProDailyTechFactorsFieldMaBfq20,
	FundProDailyTechFactorsFieldMaBfq250,
	FundProDailyTechFactorsFieldMaBfq30,
	FundProDailyTechFactorsFieldMaBfq5,
	FundProDailyTechFactorsFieldMaBfq60,
	FundProDailyTechFactorsFieldMaBfq90,
	FundProDailyTechFactorsFieldMacdBfq,
	FundProDailyTechFactorsFieldMacdDeaBfq,
	FundProDailyTechFactorsFieldMacdDifBfq,
	FundProDailyTechFactorsFieldMassBfq,
	FundProDailyTechFactorsFieldMaMassBfq,
	FundProDailyTechFactorsFieldMfiBfq,
	FundProDailyTechFactorsFieldMtmBfq,
	FundProDailyTechFactorsFieldMtmmaBfq,
	FundProDailyTechFactorsFieldObvBfq,
	FundProDailyTechFactorsFieldPsyBfq,
	FundProDailyTechFactorsFieldPsymaBfq,
	FundProDailyTechFactorsFieldRocBfq,
	FundProDailyTechFactorsFieldMarocBfq,
	FundProDailyTechFactorsFieldRsiBfq12,
	FundProDailyTechFactorsFieldRsiBfq24,
	FundProDailyTechFactorsFieldRsiBfq6,
	FundProDailyTechFactorsFieldTaqDownBfq,
	FundProDailyTechFactorsFieldTaqMidBfq,
	FundProDailyTechFactorsFieldTaqUpBfq,
	FundProDailyTechFactorsFieldTrixBfq,
	FundProDailyTechFactorsFieldTrmaBfq,
	FundProDailyTechFactorsFieldVrBfq,
	FundProDailyTechFactorsFieldWrBfq,
	FundProDailyTechFactorsFieldWr1Bfq,
	FundProDailyTechFactorsFieldXsiiTd1Bfq,
	FundProDailyTechFactorsFieldXsiiTd2Bfq,
	FundProDailyTechFactorsFieldXsiiTd3Bfq,
	FundProDailyTechFactorsFieldXsiiTd4Bfq,
}

// fundProDailyTechFactorsAPIName is the name of the fund_factor_pro API, it also keys the
// rate limit declared by the API in apiRateLimits.
const fundProDailyTechFactorsAPIName = "fund_factor_pro"

// FundProDailyTechFactorsParams holds the input parameters of the fund_factor_pro API.
// Every parameter is optional.
type FundProDailyTechFactorsParams struct {
	// TSCode is the TS fund code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FundProDailyTechFactorsParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("fund_factor_pro: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(fundProDailyTechFactorsAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(fundProDailyTechFactorsAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if err := validateDate(fundProDailyTechFactorsAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(fundProDailyTechFactorsFields, field) {
			return fmt.Errorf("fund_factor_pro: unknown field %q", field)
		}
	}

	return nil
}

// FundProDailyTechFactorsItem is one row of the fund_factor_pro response.
type FundProDailyTechFactorsItem struct {
	TSCode         string  `json:"ts_code"`
	TradeDate      string  `json:"trade_date"`
	TradeDateDoris string  `json:"trade_date_doris"`
	Open           float64 `json:"open"`
	High           float64 `json:"high"`
	Low            float64 `json:"low"`
	Close          float64 `json:"close"`
	PreClose       float64 `json:"pre_close"`
	Change         float64 `json:"change"`
	PctChange      float64 `json:"pct_change"`
	Vol            float64 `json:"vol"`
	Amount         float64 `json:"amount"`
	AsiBfq         float64 `json:"asi_bfq"`
	AsitBfq        float64 `json:"asit_bfq"`
	AtrBfq         float64 `json:"atr_bfq"`
	BbiBfq         float64 `json:"bbi_bfq"`
	Bias1Bfq       float64 `json:"bias1_bfq"`
	Bias2Bfq       float64 `json:"bias2_bfq"`
	Bias3Bfq       float64 `json:"bias3_bfq"`
	BollLowerBfq   float64 `json:"boll_lower_bfq"`
	BollMidBfq     float64 `json:"boll_mid_bfq"`
	BollUpperBfq   float64 `json:"boll_upper_bfq"`
	BrarArBfq      float64 `json:"brar_ar_bfq"`
	BrarBrBfq      float64 `json:"brar_br_bfq"`
	CciBfq         float64 `json:"cci_bfq"`
	CrBfq          float64 `json:"cr_bfq"`
	DfmaDifBfq     float64 `json:"dfma_dif_bfq"`
	DfmaDifmaBfq   float64 `json:"dfma_difma_bfq"`
	DmiAdxBfq      float64 `json:"dmi_adx_bfq"`
	DmiAdxrBfq     float64 `json:"dmi_adxr_bfq"`
	DmiMdiBfq      float64 `json:"dmi_mdi_bfq"`
	DmiPdiBfq      float64 `json:"dmi_pdi_bfq"`
	Downdays       float64 `json:"downdays"`
	Updays         float64 `json:"updays"`
	DpoBfq         float64 `json:"dpo_bfq"`
	MadpoBfq       float64 `json:"madpo_bfq"`
	EmaBfq10       float64 `json:"ema_bfq_10"`
	EmaBfq20       float64 `json:"ema_bfq_20"`
	EmaBfq250      float64 `json:"ema_bfq_250"`
	EmaBfq30       float64 `json:"ema_bfq_30"`
	EmaBfq5        float64 `json:"ema_bfq_5"`
	EmaBfq60       float64 `json:"ema_bfq_60"`
	EmaBfq90       float64 `json:"ema_bfq_90"`
	EmvBfq         float64 `json:"emv_bfq"`
	MaemvBfq       float64 `json:"maemv_bfq"`
	Expma12Bfq     float64 `json:"expma_12_bfq"`
	Expma50Bfq     float64 `json:"expma_50_bfq"`
	KdjBfq         float64 `json:"kdj_bfq"`
	KdjDBfq        float64 `json:"kdj_d_bfq"`
	KdjKBfq        float64 `json:"kdj_k_bfq"`
	KtnDownBfq     float64 `json:"ktn_down_bfq"`
	KtnMidBfq      float64 `json:"ktn_mid_bfq"`
	KtnUpperBfq    float64 `json:"ktn_upper_bfq"`
	Lowdays        float64 `json:"lowdays"`
	Topdays        float64 `json:"topdays"`
	MaBfq10        float64 `json:"ma_bfq_10"`
	MaBfq20        float64 `json:"ma_bfq_20"`
	MaBfq250       float64 `json:"ma_bfq_250"`
	MaBfq30        float64 `json:"ma_bfq_30"`
	MaBfq5         float64 `json:"ma_bfq_5"`
	MaBfq60        float64 `json:"ma_bfq_60"`
	MaBfq90        float64 `json:"ma_bfq_90"`
	MacdBfq        float64 `json:"macd_bfq"`
	MacdDeaBfq     float64 `json:"macd_dea_bfq"`
	MacdDifBfq     float64 `json:"macd_dif_bfq"`
	MassBfq        float64 `json:"mass_bfq"`
	MaMassBfq      float64 `json:"ma_mass_bfq"`
	MfiBfq         float64 `json:"mfi_bfq"`
	MtmBfq         float64 `json:"mtm_bfq"`
	MtmmaBfq       float64 `json:"mtmma_bfq"`
	ObvBfq         float64 `json:"obv_bfq"`
	PsyBfq         float64 `json:"psy_bfq"`
	PsymaBfq       float64 `json:"psyma_bfq"`
	RocBfq         float64 `json:"roc_bfq"`
	MarocBfq       float64 `json:"maroc_bfq"`
	RsiBfq12       float64 `json:"rsi_bfq_12"`
	RsiBfq24       float64 `json:"rsi_bfq_24"`
	RsiBfq6        float64 `json:"rsi_bfq_6"`
	TaqDownBfq     float64 `json:"taq_down_bfq"`
	TaqMidBfq      float64 `json:"taq_mid_bfq"`
	TaqUpBfq       float64 `json:"taq_up_bfq"`
	TrixBfq        float64 `json:"trix_bfq"`
	TrmaBfq        float64 `json:"trma_bfq"`
	VrBfq          float64 `json:"vr_bfq"`
	WrBfq          float64 `json:"wr_bfq"`
	Wr1Bfq         float64 `json:"wr1_bfq"`
	XsiiTd1Bfq     float64 `json:"xsii_td1_bfq"`
	XsiiTd2Bfq     float64 `json:"xsii_td2_bfq"`
	XsiiTd3Bfq     float64 `json:"xsii_td3_bfq"`
	XsiiTd4Bfq     float64 `json:"xsii_td4_bfq"`
}

// FundProDailyTechFactorsList is a list of fund_factor_pro rows.
type FundProDailyTechFactorsList []*FundProDailyTechFactorsItem

// ProDailyTechFactors returns the daily technical factors of the exchange traded
// funds, the factors suffixed with _bfq are computed on the unadjusted
// quotes and the data covers the whole history.
//
// API: fund_factor_pro, see https://tushare.pro/document/2?doc_id=359.
// The API requires 5000 points, which allows 30 requests per minute, 8000
// points allow 500 requests per minute. It returns at most 8000 rows per
// request. It documents no limit and offset, so the request is not paginated.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) ProDailyTechFactors(ctx context.Context, params *FundProDailyTechFactorsParams, opts ...*RequestOption) (FundProDailyTechFactorsList, error) {
	if params == nil {
		params = &FundProDailyTechFactorsParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: fundProDailyTechFactorsAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundProDailyTechFactorsList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
