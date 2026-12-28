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
