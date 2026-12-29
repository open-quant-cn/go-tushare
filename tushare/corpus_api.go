package tushare

// CorpusAPI groups the large model corpus APIs of Tushare, every corpus API
// is a method of it.
type CorpusAPI struct {
	c *Client
}

// NewCorpusAPI creates a CorpusAPI that sends its requests with the given
// client.
func NewCorpusAPI(client *Client) CorpusAPI {
	return CorpusAPI{
		c: client,
	}
}
