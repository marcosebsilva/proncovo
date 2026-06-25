package types

import "time"

type ScrapedRawListing struct {
	RawData     string
	ScrapedAt   time.Time
}
