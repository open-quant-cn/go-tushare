package tushare

// FuturesAPI groups the futures APIs of Tushare, every futures API is a
// method of it.
type FuturesAPI struct {
	c *Client
}

// NewFuturesAPI creates a FuturesAPI that sends its requests with the given
// client.
func NewFuturesAPI(client *Client) FuturesAPI {
	return FuturesAPI{
		c: client,
	}
}
