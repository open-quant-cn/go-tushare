package tushare

// FundAPI groups the fund APIs of Tushare, every fund API is a method of it.
type FundAPI struct {
	c *Client
}

// NewFundAPI creates a FundAPI that sends its requests with the given client.
func NewFundAPI(client *Client) FundAPI {
	return FundAPI{
		c: client,
	}
}
