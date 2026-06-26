package main

import (
	"context"
	"data_collector/scraper/internal/pkg/loader"
	"data_collector/scraper/internal/pkg/scrapers/hamilton"
	"data_collector/scraper/internal/types"
	"fmt"
	"sync"
	"time"
)

type scraperCreator func(listingChannel chan<- *types.ScrapedRawListing) types.Scraper

var scraperGenerators = []scraperCreator{
	hamilton.New,
}

func main() {
	var wgScrapers sync.WaitGroup

	listingSnapshots := make(chan *types.ScrapedRawListing)
	scrapers := make([]types.Scraper, len(scraperGenerators))

	// create scrapper instances
	for i, createScraper := range scraperGenerators {
		scrapers[i] = createScraper(listingSnapshots)
	}

	//create loader
	ctx := context.Background()
	l, err := loader.New(ctx, listingSnapshots)
	if err != nil {
		panic(err)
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
	go func() {
		wgScrapers.Wait()
		fmt.Println("All scrapers finished in ", time.Since(start))
		close(listingSnapshots)
	}()

	l.Run()
}
