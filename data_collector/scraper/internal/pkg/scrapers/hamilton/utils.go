package hamilton

import (
	"data_collector/scraper/internal/types"
	"regexp"
	"strconv"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/gocolly/colly"
)

func extractPage(href string) int {
	re := regexp.MustCompile(`pagination\('[^']*',\s*'([^']*)'`)
	matches := re.FindStringSubmatch(href)

	if len(matches) < 2 {
		return 0
	}

	num, err := strconv.Atoi(matches[1])

	if err != nil {
		return 0
	}

	return num
}

// TODO: add missing fields to the ScrapedRawListing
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


