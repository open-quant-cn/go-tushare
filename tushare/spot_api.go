package tushare

// SpotAPI groups the spot APIs of Tushare, every spot API is a method of it.
type SpotAPI struct {
	c *Client
}

// NewSpotAPI creates a SpotAPI that sends its requests with the given client.
func NewSpotAPI(client *Client) SpotAPI {
	return SpotAPI{
		c: client,
	}
}
