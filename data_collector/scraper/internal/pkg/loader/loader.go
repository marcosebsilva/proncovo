package loader

import (
	"context"
	"data_collector/core/pkg/database"
	"data_collector/scraper/internal/types"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type loaderStruct struct {
	queries          *database.Queries
	ctx              context.Context
	scrapedSnapshots <-chan *types.ScrapedRawListing
	conn             *pgx.Conn
}

//TODO: check if a call per scraped item wont fuck up or create too many connections or whatever
func New(ctx context.Context, rawSnapshots <-chan *types.ScrapedRawListing) (types.Loader, error) {
	conn, err := connection(ctx)
	// TODO: do something here
	if err != nil {
		return nil, err
	}

	return &loaderStruct{
		scrapedSnapshots: rawSnapshots,
		queries:          database.New(conn),
		ctx:              ctx,
		conn:             conn,
	}, nil
}

//TODO: keep in memory reference to prevent querying the sources every time;
func (l *loaderStruct) Run() {
	for snapshot := range l.scrapedSnapshots {
		// TODO: check if hash exists
		// it should match the listing key + hash combination,
		// considering that we might have duplicated listings
		h := hash(snapshot.RawData)
		data, err := l.queries.GetRawListingSnapshotByHash(l.ctx, h)

		if err != nil {
			fmt.Print("ERROR", err)
		} else {
			fmt.Print(data)
		}
		
		//TODO:implement logic to create a RawListing first and
		// then associate it with this RawListingSnapshot

	}

	l.conn.Close(l.ctx)
}

