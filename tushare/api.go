package tushare

// APIClient groups the Tushare APIs by domain.
type APIClient struct {
	// Stock holds the stock APIs.
	Stock StockAPI
	// Fund holds the fund APIs.
	Fund FundAPI
	// Index holds the index APIs.
	Index IndexAPI
	// Bond holds the bond APIs.
	Bond BondAPI
	// Macro holds the macroeconomic APIs.
	Macro MacroAPI
	// Forex holds the foreign exchange APIs.
	Forex ForexAPI
	// Futures holds the futures APIs.
	Futures FuturesAPI
	// Spot holds the spot APIs.
	Spot SpotAPI
	// Options holds the options APIs.
	Options OptionsAPI
	// Corpus holds the large model corpus APIs.
	Corpus CorpusAPI

	client *Client
}

// New creates an APIClient with the provided configuration and options.
func New(config ClientConfig, opts ...ClientOption) (*APIClient, error) {
	client, err := NewClient(config, opts...)
	if err != nil {
		return nil, err
	}

	return &APIClient{
		Stock:   NewStockAPI(client),
		Fund:    NewFundAPI(client),
		Index:   NewIndexAPI(client),
		Bond:    NewBondAPI(client),
		Macro:   NewMacroAPI(client),
		Forex:   NewForexAPI(client),
		Futures: NewFuturesAPI(client),
		Spot:    NewSpotAPI(client),
		Options: NewOptionsAPI(client),
		Corpus:  NewCorpusAPI(client),
		client:  client,
	}, nil
}

// Close closes the HTTP client shared by every API of the APIClient. It is
// safe to call it more than once.
func (a *APIClient) Close() error {
	return a.client.Transport.Close()
}
