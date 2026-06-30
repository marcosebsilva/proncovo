package types

import "time"

type ScrapedRawListing struct {
	Source     string 
	URL        string
	ListingKey int32
	RawData    string
	ScrapedAt  time.Time
}
