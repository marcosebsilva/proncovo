package types

import "time"

type ScrapedRawListing struct {
	Source     string 
	URL        string
	ListingKey string
	RawData    string
	ScrapedAt  time.Time
}
