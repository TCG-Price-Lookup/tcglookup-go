# tcglookup-go

[![Go Reference](https://pkg.go.dev/badge/github.com/TCG-Price-Lookup/tcglookup-go.svg)](https://pkg.go.dev/github.com/TCG-Price-Lookup/tcglookup-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/TCG-Price-Lookup/tcglookup-go)](https://goreportcard.com/report/github.com/TCG-Price-Lookup/tcglookup-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Powered by TCG Price Lookup](https://img.shields.io/badge/powered%20by-TCG%20Price%20Lookup-purple.svg)](https://tcgpricelookup.com/tcg-api)

The official Go SDK for the [**TCG Price Lookup API**](https://tcgpricelookup.com/tcg-api) — live trading card prices across **Pokemon, Magic: The Gathering, Yu-Gi-Oh!, Disney Lorcana, One Piece TCG, Star Wars: Unlimited, and Flesh and Blood**.

One API for every major trading card game. TCGPlayer market prices, eBay sold averages, and PSA / BGS / CGC graded comps — all in one place.

## Install

```bash
go get github.com/TCG-Price-Lookup/tcglookup-go
```

## Quickstart

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/TCG-Price-Lookup/tcglookup-go/tcglookup"
)

func main() {
    client := tcglookup.NewClient("tlk_live_...")
    ctx := context.Background()

    results, err := client.Cards.Search(ctx, &tcglookup.CardSearchParams{
        Q:     "charizard",
        Game:  "pokemon",
        Limit: 5,
    })
    if err != nil {
        log.Fatal(err)
    }

    for _, card := range results.Data {
        fmt.Printf("%s — %s\n", card.Name, card.Set.Name)
    }
}
```

## Get an API key

Sign up at [tcgpricelookup.com/tcg-api](https://tcgpricelookup.com/tcg-api). Free tier includes 10,000 requests per month with TCGPlayer market prices. Trader plan unlocks eBay sold averages, PSA / BGS / CGC graded prices, and full price history.

## API surface

### Cards

```go
// Search
client.Cards.Search(ctx, &tcglookup.CardSearchParams{
    Q:     "blue-eyes white dragon",
    Game:  "yugioh",      // pokemon | mtg | yugioh | onepiece | lorcana | swu | fab
    Set:   "lob",
    Limit: 20,
    Offset: 0,
})

// Get one
card, err := client.Cards.Get(ctx, "<card-uuid>")

// Daily price history (Trader plan)
hist, err := client.Cards.History(ctx, "<card-uuid>", &tcglookup.HistoryParams{
    Period: "30d", // 7d | 30d | 90d | 1y
})
```

### Sets

```go
sets, _ := client.Sets.List(ctx, &tcglookup.SetListParams{Game: "mtg", Limit: 50})
```

### Games

```go
games, _ := client.Games.List(ctx, nil)
```

### Batch lookups

Pass any slice of IDs and the SDK auto-chunks into 20-ID batches:

```go
ids := []string{"uuid1", "uuid2", /* ... */}
results, _ := client.Cards.Search(ctx, &tcglookup.CardSearchParams{IDs: ids})
```

## Error handling

```go
import "errors"

results, err := client.Cards.History(ctx, "<uuid>", nil)
if err != nil {
    var planErr *tcglookup.PlanAccessError
    var rateErr *tcglookup.RateLimitError
    switch {
    case errors.As(err, &planErr):
        log.Println("History requires Trader plan — upgrade at tcgpricelookup.com/tcg-api")
    case errors.As(err, &rateErr):
        log.Printf("Rate limited. Quota: %d/%d", client.RateLimit.Remaining, client.RateLimit.Limit)
    default:
        log.Fatal(err)
    }
}
```

Available error types: `*Error` (base), `*AuthenticationError`, `*PlanAccessError`, `*NotFoundError`, `*RateLimitError`.

## Configuration

```go
client := tcglookup.NewClient("tlk_live_...",
    tcglookup.WithBaseURL("https://api.tcgpricelookup.com/v1"),
    tcglookup.WithHTTPClient(&http.Client{Timeout: 60 * time.Second}),
    tcglookup.WithUserAgent("my-app/1.0"),
)
```

## Sister SDKs

- [tcglookup-js](https://github.com/TCG-Price-Lookup/tcglookup-js) — JavaScript / TypeScript
- [tcglookup-py](https://github.com/TCG-Price-Lookup/tcglookup-py) — Python
- [tcglookup-rs](https://github.com/TCG-Price-Lookup/tcglookup-rs) — Rust
- [tcglookup-php](https://github.com/TCG-Price-Lookup/tcglookup-php) — PHP
- [tcglookup CLI](https://www.npmjs.com/package/tcglookup) — terminal client
- [tcg-api-examples](https://github.com/TCG-Price-Lookup/tcg-api-examples) — runnable code samples in 8 languages
- [tcg-discord-bot](https://github.com/TCG-Price-Lookup/tcg-discord-bot) — self-hosted Discord bot with slash commands

The full developer ecosystem index lives at **[awesome-tcg](https://github.com/TCG-Price-Lookup/awesome-tcg)**.

## License

MIT — see [LICENSE](LICENSE).

---

Built by [TCG Price Lookup](https://tcgpricelookup.com). Get a free API key at [tcgpricelookup.com/tcg-api](https://tcgpricelookup.com/tcg-api).
