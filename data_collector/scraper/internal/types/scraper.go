package types

type Scraper interface {
	Scrape()
	Metadata() ScraperMetadata
}

type ScraperMetadata struct {
	Name    string
	ID      string
	BaseUrl string
}
