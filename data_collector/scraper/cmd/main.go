package main

import (
	"data_collector/scraper/internal/loader"
	"data_collector/scraper/internal/pkg/hamilton_scraper"
	"data_collector/scraper/internal/types"
	"fmt"
	"sync"
	"time"
)

type scraperCreator func(listingChannel chan<- *types.ScrapedRawListing) types.Scraper

var scraperGenerators = []scraperCreator{
	hamilton_scraper.New,
}

func main() {
	var wgScrapers sync.WaitGroup

	listingSnapshots := make(chan *types.ScrapedRawListing)
	scrapers := make([]types.Scraper, len(scraperGenerators))

	// create scrapper instances
	for i, createScraper := range scraperGenerators {
		scrapers[i] = createScraper(listingSnapshots)
	}

	start := time.Now()
	// run scrapers
	for _, scraper := range scrapers {
		wgScrapers.Go(func() {
			fmt.Printf("Starting Hamilton Scraper")
			scraper.Scrape()
		})
	}
	fmt.Println("Scrapers started!")


	// launches routine that closes channel after all scrapers are done
	go func(){
		wgScrapers.Wait()
		fmt.Println("All scrapers finished in ", time.Since(start))
		close(listingSnapshots)
	}()


	for snapshot := range listingSnapshots {
		loader.Load(snapshot)
	}

}
