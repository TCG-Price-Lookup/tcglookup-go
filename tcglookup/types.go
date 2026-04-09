package tcglookup

// Card represents a single trading card with its current prices.
type Card struct {
	ID              string     `json:"id"`
	TcgplayerID     *int       `json:"tcgplayer_id"`
	Name            string     `json:"name"`
	Number          *string    `json:"number"`
	Rarity          *string    `json:"rarity"`
	Variant         *string    `json:"variant"`
	ImageURL        *string    `json:"image_url"`
	LastPriceUpdate *string    `json:"last_price_update,omitempty"`
	UpdatedAt       string     `json:"updated_at"`
	Set             CardSetRef `json:"set"`
	Game            CardGameRef `json:"game"`
	Prices          CardPrices `json:"prices"`
}

// CardSetRef is the embedded set reference on a Card.
type CardSetRef struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// CardGameRef is the embedded game reference on a Card.
type CardGameRef struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// CardPrices holds raw and graded prices for a card.
type CardPrices struct {
	Raw    map[string]RawConditionPrices `json:"raw"`
	Graded map[string]map[string]GradedGradePrices `json:"graded,omitempty"`
}

// RawConditionPrices holds the source-keyed prices for one raw condition.
type RawConditionPrices struct {
	TCGPlayer *TCGPlayerPrices `json:"tcgplayer,omitempty"`
	Ebay      *EbayAverages    `json:"ebay,omitempty"`
}

// TCGPlayerPrices holds the four standard TCGPlayer price points.
type TCGPlayerPrices struct {
	Market *float64 `json:"market"`
	Low    *float64 `json:"low"`
	Mid    *float64 `json:"mid"`
	High   *float64 `json:"high"`
}

// EbayAverages holds rolling-window averages from eBay sold listings.
type EbayAverages struct {
	Avg1d  *float64 `json:"avg_1d"`
	Avg7d  *float64 `json:"avg_7d"`
	Avg30d *float64 `json:"avg_30d"`
}

// GradedGradePrices is the per-source price block for a single grade.
type GradedGradePrices struct {
	Ebay      *EbayAverages `json:"ebay,omitempty"`
	TCGPlayer *EbayAverages `json:"tcgplayer,omitempty"`
}

// CardSearchParams configures CardsResource.Search.
type CardSearchParams struct {
	// Q is a free-text search across card name, set name, and number.
	Q string
	// IDs is a batch lookup. The SDK auto-chunks anything above 20.
	IDs []string
	// Game slug: pokemon, mtg, yugioh, onepiece, lorcana, swu, fab.
	Game string
	// Set slug.
	Set string
	// Limit is 1-100, default 20.
	Limit int
	// Offset is the pagination offset, default 0.
	Offset int
}

// CardSearchResponse is the paginated search result.
type CardSearchResponse struct {
	Data   []Card `json:"data"`
	Total  int    `json:"total"`
	Limit  int    `json:"limit"`
	Offset int    `json:"offset"`
}

// HistoryParams configures CardsResource.History.
type HistoryParams struct {
	// Period: 7d, 30d, 90d, 1y. Defaults to 30d on the backend.
	Period string
}

// HistoryResponse is the daily price history payload.
type HistoryResponse struct {
	Data   []HistoryDay `json:"data"`
	Period string       `json:"period"`
}

// HistoryDay is one day of price observations.
type HistoryDay struct {
	Date   string           `json:"date"`
	Prices []HistoryPriceRow `json:"prices"`
}

// HistoryPriceRow is one observation within a day.
type HistoryPriceRow struct {
	Source       string   `json:"source"`
	Condition    *string  `json:"condition"`
	Grader       *string  `json:"grader"`
	Grade        *string  `json:"grade"`
	PriceMarket  *float64 `json:"price_market"`
	PriceLow     *float64 `json:"price_low"`
	PriceMid     *float64 `json:"price_mid"`
	PriceHigh    *float64 `json:"price_high"`
	Avg1d        *float64 `json:"avg_1d"`
	Avg7d        *float64 `json:"avg_7d"`
	Avg30d       *float64 `json:"avg_30d"`
}

// SetSummary is one row in the sets list.
type SetSummary struct {
	ID         string  `json:"id"`
	Slug       string  `json:"slug"`
	Name       string  `json:"name"`
	Game       string  `json:"game"`
	Count      int     `json:"count"`
	ReleasedAt *string `json:"released_at"`
}

// SetListResponse is the paginated set list.
type SetListResponse struct {
	Data   []SetSummary `json:"data"`
	Total  int          `json:"total"`
	Limit  int          `json:"limit"`
	Offset int          `json:"offset"`
}

// SetListParams configures SetsResource.List.
type SetListParams struct {
	Game   string
	Limit  int
	Offset int
}

// GameSummary is one row in the games list.
type GameSummary struct {
	ID    string `json:"id"`
	Slug  string `json:"slug"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// GameListResponse is the paginated game list.
type GameListResponse struct {
	Data   []GameSummary `json:"data"`
	Total  int           `json:"total"`
	Limit  int           `json:"limit"`
	Offset int           `json:"offset"`
}

// GameListParams configures GamesResource.List.
type GameListParams struct {
	Limit  int
	Offset int
}
