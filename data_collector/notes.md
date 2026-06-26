- Remove PII before loading to align with compliance
- Keep snapshots
- Im using workerpool pattern in Go
- Instrumentation will use OpenTelemetry, Prometheus and Grafana Alloy as base, Loki for logs and eventually Tempo for tracing

## testing strategies for pipeline
https://soda.io/fr/blog/test-data-pipelines-practical-framework

## todo
- [x] fix builders for hamilton (maybe add tagged structs)
- [x] add loader module
    - ScrapedRawListing is not keeping a reference to Source or SourceListing ID. This means that
    everytime the Loader tries to loads a ScrapedRawListing, it has to infeer those metadatas, which is definitly not its responsibility. To solve this, ScrapedRawListing should contain *some* values related to the scraped source or whatever. I need to find a way to make the fields inside ScrapedRawListing required


- add tests
- document on draw.io

- define metrics to collect
- instrument hamilton

- dockerize
- create pipeline


Relevant info:
- Listing Type (rent, buy)
- Listing Description
- Listing Source
- Listing Price
    - Property price
    - Complex price
- Listing Code
    - Local (in my db)
    - OnSource

- Property Details
    - Rooms
        - Count
    - Bathrooms
        - Count
    - Garage
        - Exists (null, false, true)
        - Count
    - Area
        - Total
        - Constructed
        - Etc
    - Type (home, apartment, lot)
    - Location
        - City
        - Neighbourhood
    - Photos[]
    - Features
        - Furniture
        - Shared Gym
        - Recent painting

- Created at
- Updated at
