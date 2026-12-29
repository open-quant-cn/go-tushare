package tushare

// OptionsAPI groups the options APIs of Tushare, every options API is a
// method of it.
type OptionsAPI struct {
	c *Client
}

// NewOptionsAPI creates an OptionsAPI that sends its requests with the given
// client.
func NewOptionsAPI(client *Client) OptionsAPI {
	return OptionsAPI{
		c: client,
	}
}
