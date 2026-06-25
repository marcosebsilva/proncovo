package hamilton_scraper

import (
	"data_collector/scraper/internal/types"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/gocolly/colly"
)

func buildScrapedRawListing(e *colly.HTMLElement) (*types.ScrapedRawListing, error) {
	html, err := goquery.OuterHtml(e.DOM)

	if err != nil {
		return nil, nil
	}

	return &types.ScrapedRawListing{
		RawData:   html,
		ScrapedAt: time.Now(),
	}, nil
}

// func buildRawListing(e *colly.HTMLElement) (core.RawListing, *core.RawListingSnapshot) {
// 	return core.RawListing{
// 		ID:               "ID",
// 		SourceName:       "hamilton",
// 		SourceUrl:        "url",
// 		SourceListingKey: "listingkey",
// 		FirstSeenAt:      time.Now(),
// 		LastSeenAt:       time.Now(),
// 	}, nil
// }
