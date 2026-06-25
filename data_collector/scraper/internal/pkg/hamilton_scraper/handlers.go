package hamilton_scraper

import (
	"data_collector/scraper/internal/types"
	"fmt"
	"log"

	"github.com/gocolly/colly"
)

func newPaginationHandler(collector *colly.Collector, url string) (string, colly.HTMLCallback) {
	selector := ".pagination li:nth-last-child(2)"

	callback := func(e *colly.HTMLElement) {
		if e.DOM.HasClass("disabled") {
			return
		}

		href := e.ChildAttr("a", "href")
		page := extractPage(href)
		collector.Visit(fmt.Sprintf(url, page))
	}

	return selector, callback

}

func newPropertyCardHandler(channel chan<- *types.ScrapedRawListing) (string, colly.HTMLCallback) {
	selector := "article.c49-property-card"

	callback := func(e *colly.HTMLElement) {
		scraped, err := buildScrapedRawListing(e)

		if err != nil {
			log.Fatal("Failed to build snapshot for: ", e.DOM)
		}

		channel <- scraped
	}

	return selector, callback
}

func onScraped(e *colly.Response) {
	fmt.Println("Scraped a page.")
}

func onRequest(e *colly.Request) {
	fmt.Println("Requested a page.")
}
