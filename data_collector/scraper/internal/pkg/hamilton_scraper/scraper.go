package hamilton_scraper

import (
	"data_collector/scraper/internal/types"
	"fmt"
	"github.com/gocolly/colly"
	"github.com/google/uuid"
)

type HamiltonScraper struct {
	collector *colly.Collector
	metadata  types.ScraperMetadata
}

const (
	baseUrl   = "https://www.hamiltonoliveiraimoveis.com/imobiliaria/itabirito-mg/imoveis/53/%d"
	name      = "Hamilton Oliveira"
	userAgent = "data_collector/v0.0 repo: github.com/marcosebsilva/data_collector"
)

func New(listingChannel chan<- *types.ScrapedRawListing) types.Scraper {
	// setup metadata
	metadata := types.ScraperMetadata{
		Name:    name,
		ID:      uuid.New().String(),
		BaseUrl: baseUrl,
	}

	// setup collector
	collector := colly.NewCollector(
		colly.Async(true),
	)

	collector.UserAgent = userAgent

	// register handlers
	collector.OnHTML(newPropertyCardHandler(listingChannel))
	collector.OnHTML(newPaginationHandler(collector, metadata.BaseUrl))
	collector.OnScraped(onScraped)
	collector.OnRequest(onRequest)

	return &HamiltonScraper{
		metadata:  metadata,
		collector: collector,
	}
}

func (s *HamiltonScraper) Metadata() types.ScraperMetadata {
	return s.metadata
}

func (s *HamiltonScraper) Scrape() {
	s.collector.Visit(fmt.Sprintf(s.metadata.BaseUrl, 1))
	s.collector.Wait()
}
