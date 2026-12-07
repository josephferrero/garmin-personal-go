# garmin-personal-go

Zero-dependency Go SDK for the official **Garmin Connect Personal API v1** (`https://personal.connectapi.garmin.com`).

## Features

- **Zero external dependencies** — Go standard library only.
- **Full Personal API v1 coverage** — Token exchange plus all 27 read-only endpoints across Activities, Health & Biometrics, Wellness, and Women's Health.
- **Automatic 24h JWT management** — Exchanges your Personal API Key for a Bearer JWT, parses its `exp` claim, caches it via a pluggable `TokenStore` (`MemoryTokenStore`, `FileTokenStore`, or your own database store), and refreshes before expiry or on `401`.
- **Rate-limit friendly** — Built-in client-side request pacing (default 1 req/s), exponential backoff with jitter on `429`/`5xx`, Garmin JSON rate-limit payload parsing (`ErrRateLimited`), and `SplitDateRange` for 28-day window chunking.
- **Lossless JSON** — Every response struct preserves `Raw json.RawMessage` alongside typed fields.

## Installation

```bash
go get github.com/josephferrero/garmin-personal-go@latest
```

## Quickstart

Generate a Personal API Key in **Garmin Connect Web → Account Settings → Personal API Key**.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/josephferrero/garmin-personal-go"
)

func main() {
	client, err := garmin.NewClient(
		os.Getenv("GARMIN_PERSONAL_API_KEY"),
		garmin.WithTokenStore(garmin.NewFileTokenStore(".garmin-token.json")),
	)
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	end := garmin.Today()
	start := end.AddDays(-13)

	hrv, err := client.Health.HRVRange(ctx, start, end)
	if err != nil {
		log.Fatal(err)
	}
	for _, day := range hrv.HRVSummaries {
		fmt.Printf("%s  HRV=%.0f ms (%s)\n", day.CalendarDate, day.LastNightAvg, day.Status)
	}
}
```

## Chunking Long Date Ranges

Garmin caps several historical endpoints (such as HRV, sleep summaries, and daily summaries) at ~28–31 days per request:

```go
for _, chunk := range garmin.SplitDateRange(start, end, 28) {
	summaries, err := client.Wellness.DailySummariesV2(ctx, chunk.Start, chunk.End)
	// ...
}
```

## License

MIT — see [LICENSE](LICENSE).
