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

func (l *loaderStruct) Run() {
	for snapshot := range l.scrapedSnapshots {
		// check if hash exists
		h := hash(snapshot.RawData)
		data, err := l.queries.GetRawListingSnapshotByHash(l.ctx, h)

		if err != nil {
			fmt.Print("ERROR", err)
		} else {
			fmt.Print(data)
		}

		// check if RawListing with the same ListingKey exists

	}

	l.conn.Close(l.ctx)
}

