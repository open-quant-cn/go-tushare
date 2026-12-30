package tushare

import (
	"fmt"
	"time"
)

// StockAPI groups the stock APIs of Tushare, every stock API is a method of
// it.
type StockAPI struct {
	c *Client
}

// NewStockAPI creates a StockAPI that sends its requests with the given
// client.
func NewStockAPI(client *Client) StockAPI {
	return StockAPI{
		c: client,
	}
}

// Exchange is the exchange code of a Tushare API. Every API accepts its own
// subset of the codes, the parameters of an API reject the codes it does not
// support.
type Exchange string

const (
	// ExchangeSSE is the Shanghai Stock Exchange.
	ExchangeSSE Exchange = "SSE"
	// ExchangeSZSE is the Shenzhen Stock Exchange.
	ExchangeSZSE Exchange = "SZSE"
	// ExchangeBSE is the Beijing Stock Exchange.
	ExchangeBSE Exchange = "BSE"
	// ExchangeCFFEX is the China Financial Futures Exchange.
	ExchangeCFFEX Exchange = "CFFEX"
	// ExchangeSHFE is the Shanghai Futures Exchange.
	ExchangeSHFE Exchange = "SHFE"
	// ExchangeCZCE is the Zhengzhou Commodity Exchange.
	ExchangeCZCE Exchange = "CZCE"
	// ExchangeDCE is the Dalian Commodity Exchange.
	ExchangeDCE Exchange = "DCE"
	// ExchangeINE is the Shanghai International Energy Exchange.
	ExchangeINE Exchange = "INE"
	// ExchangeGFEX is the Guangzhou Futures Exchange.
	ExchangeGFEX Exchange = "GFEX"
)

// StockPeriodicBarFreq is the frequency of the bars returned by the weekly and
// monthly quote APIs.
type StockPeriodicBarFreq string

const (
	// StockPeriodicBarFreqWeek is a weekly bar.
	StockPeriodicBarFreqWeek StockPeriodicBarFreq = "week"
	// StockPeriodicBarFreqMonth is a monthly bar.
	StockPeriodicBarFreqMonth StockPeriodicBarFreq = "month"
)

// stockPeriodicBarFreqs are the frequencies accepted by the periodic bar APIs.
var stockPeriodicBarFreqs = []StockPeriodicBarFreq{
	StockPeriodicBarFreqWeek,
	StockPeriodicBarFreqMonth,
}

// StockFinancialReportType is the report type of a financial statement.
type StockFinancialReportType string

const (
	// StockFinancialReportTypeMerged is the latest merged statement, the API default.
	StockFinancialReportTypeMerged StockFinancialReportType = "1"
	// StockFinancialReportTypeSingleQuarter is the merged statement of a single quarter.
	StockFinancialReportTypeSingleQuarter StockFinancialReportType = "2"
	// StockFinancialReportTypeAdjustedSingleQuarter is the adjusted merged statement of a single quarter.
	StockFinancialReportTypeAdjustedSingleQuarter StockFinancialReportType = "3"
	// StockFinancialReportTypeAdjustedMerged is the statement of the previous year published this year.
	StockFinancialReportTypeAdjustedMerged StockFinancialReportType = "4"
	// StockFinancialReportTypePreAdjustedMerged is the merged statement before an adjustment.
	StockFinancialReportTypePreAdjustedMerged StockFinancialReportType = "5"
	// StockFinancialReportTypeParent is the statement of the parent company.
	StockFinancialReportTypeParent StockFinancialReportType = "6"
	// StockFinancialReportTypeParentSingleQuarter is the single quarter statement of the parent company.
	StockFinancialReportTypeParentSingleQuarter StockFinancialReportType = "7"
	// StockFinancialReportTypeParentAdjustedSingleQuarter is the adjusted single quarter statement of the parent company.
	StockFinancialReportTypeParentAdjustedSingleQuarter StockFinancialReportType = "8"
	// StockFinancialReportTypeParentAdjusted is the adjusted statement of the parent company.
	StockFinancialReportTypeParentAdjusted StockFinancialReportType = "9"
	// StockFinancialReportTypeParentPreAdjusted is the statement of the parent company before an adjustment.
	StockFinancialReportTypeParentPreAdjusted StockFinancialReportType = "10"
	// StockFinancialReportTypeParentPreAdjustedMerged is the merged statement of the parent company before an adjustment.
	StockFinancialReportTypeParentPreAdjustedMerged StockFinancialReportType = "11"
	// StockFinancialReportTypeParentPreAdjustedStatement is the statement of the parent company before a change.
	StockFinancialReportTypeParentPreAdjustedStatement StockFinancialReportType = "12"
)

// stockFinancialReportTypes are the report types accepted by the financial statement APIs.
var stockFinancialReportTypes = []StockFinancialReportType{
	StockFinancialReportTypeMerged,
	StockFinancialReportTypeSingleQuarter,
	StockFinancialReportTypeAdjustedSingleQuarter,
	StockFinancialReportTypeAdjustedMerged,
	StockFinancialReportTypePreAdjustedMerged,
	StockFinancialReportTypeParent,
	StockFinancialReportTypeParentSingleQuarter,
	StockFinancialReportTypeParentAdjustedSingleQuarter,
	StockFinancialReportTypeParentAdjusted,
	StockFinancialReportTypeParentPreAdjusted,
	StockFinancialReportTypeParentPreAdjustedMerged,
	StockFinancialReportTypeParentPreAdjustedStatement,
}

// StockFinancialCompanyType is the type of the company a financial statement
// belongs to.
type StockFinancialCompanyType string

const (
	// StockFinancialCompanyTypeGeneral is a general industrial or commercial company.
	StockFinancialCompanyTypeGeneral StockFinancialCompanyType = "1"
	// StockFinancialCompanyTypeBank is a bank.
	StockFinancialCompanyTypeBank StockFinancialCompanyType = "2"
	// StockFinancialCompanyTypeInsurance is an insurance company.
	StockFinancialCompanyTypeInsurance StockFinancialCompanyType = "3"
	// StockFinancialCompanyTypeSecurities is a securities company.
	StockFinancialCompanyTypeSecurities StockFinancialCompanyType = "4"
	// StockFinancialCompanyTypeDiversifiedFinance is a diversified finance company.
	StockFinancialCompanyTypeDiversifiedFinance StockFinancialCompanyType = "7"
)

// stockFinancialCompanyTypes are the company types accepted by the financial statement APIs.
var stockFinancialCompanyTypes = []StockFinancialCompanyType{
	StockFinancialCompanyTypeGeneral,
	StockFinancialCompanyTypeBank,
	StockFinancialCompanyTypeInsurance,
	StockFinancialCompanyTypeSecurities,
	StockFinancialCompanyTypeDiversifiedFinance,
}

// dateLayout is the date layout of the Tushare APIs, dates are formatted as
// YYYYMMDD.
const dateLayout = "20060102"

// validateDate checks that a date parameter of an API is empty or a real date
// formatted as YYYYMMDD.
func validateDate(apiName, name, value string) error {
	if value == "" {
		return nil
	}
	if _, err := time.Parse(dateLayout, value); err != nil {
		return fmt.Errorf("%s: invalid %s %q, expected YYYYMMDD", apiName, name, value)
	}

	return nil
}

// dateTimeLayout is the date time layout of the Tushare APIs, date times are
// formatted as YYYY-MM-DD HH:MM:SS.
const dateTimeLayout = "2006-01-02 15:04:05"

// validateDateTime checks that a date time parameter of an API is empty or a
// real moment formatted as YYYY-MM-DD HH:MM:SS.
func validateDateTime(apiName, name, value string) error {
	if value == "" {
		return nil
	}
	if _, err := time.Parse(dateTimeLayout, value); err != nil {
		return fmt.Errorf("%s: invalid %s %q, expected YYYY-MM-DD HH:MM:SS", apiName, name, value)
	}

	return nil
}
