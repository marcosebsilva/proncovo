package core

import "time"

type RawListingSnapshot struct {
	ID           string
	// foreign key to identify the underlying raw listing
	RawListingID string

	RawDataHash string
	RawData string

	CreatedAt time.Time
}

type RawListing struct {
	ID string

	SourceName       string
	SourceUrl        string
	// the key that represents this data in the source database
	SourceListingKey string

	FirstSeenAt time.Time
	LastSeenAt  time.Time
	UpdatedAt   time.Time
}
