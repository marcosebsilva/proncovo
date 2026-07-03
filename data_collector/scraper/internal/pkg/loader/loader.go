package loader

import (
	"context"
	"data_collector/core/pkg/database"
	"data_collector/scraper/internal/types"
	"errors"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type loaderStruct struct {
	queries          *database.Queries
	ctx              context.Context
	scrapedSnapshots <-chan *types.ScrapedRawListing
	conn             *pgx.Conn
	// keep sources in memory to avoid checking it on every request
	sourceIDs map[string]pgtype.UUID
}

func New(ctx context.Context, rawSnapshots <-chan *types.ScrapedRawListing) (types.Loader, error) {
	conn, err := connection(ctx)
	if err != nil {
		return nil, err
	}

	queries := database.New(conn)
	sourceIDs, err := loadSourceIDs(ctx, queries)
	if err != nil {
		if closeErr := conn.Close(ctx); closeErr != nil {
			log.Printf("failed to close loader database connection: %v", closeErr)
		}
		return nil, err
	}

	return &loaderStruct{
		scrapedSnapshots: rawSnapshots,
		queries:          queries,
		ctx:              ctx,
		conn:             conn,
		sourceIDs:        sourceIDs,
	}, nil
}

// TODO: add log
func loadSourceIDs(ctx context.Context, queries *database.Queries) (map[string]pgtype.UUID, error) {
	sources, err := queries.ListListingSources(ctx)
	if err != nil {
		return nil, err
	}

	sourceIDs := make(map[string]pgtype.UUID, len(sources))
	for _, source := range sources {
		sourceIDs[source.Name] = source.ID
	}

	return sourceIDs, nil
}

// TODO: add log
func (l *loaderStruct) Run() {
	// closes connection on Run end
	defer func() {
		if err := l.conn.Close(l.ctx); err != nil {
			log.Printf("failed to close loader database connection: %v", err)
		}
	}()

	for {
		select {
		// shutdown triggered explicitly
		case <-l.ctx.Done():
			return
		case snapshot, ok := <-l.scrapedSnapshots:
			if !ok {
				return
			}
			if err := l.load(snapshot); err != nil {
				log.Printf("failed to load raw listing snapshot: %v", err)
			}
		}
	}
}

// TODO: add log
// TODO: add tests
func (l *loaderStruct) load(snapshot *types.ScrapedRawListing) error {
	// validates that the source exists
	sourceID, ok := l.sourceIDs[snapshot.Source]
	if !ok {
		return fmt.Errorf("listing source %q was not preloaded", snapshot.Source)
	}

	// transaction setup
	tx, err := l.conn.Begin(l.ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(l.ctx)

	q := l.queries.WithTx(tx)

	// upserts the RawListing if it doesnt exist already
	rawListing, err := q.UpsertRawListing(l.ctx, database.UpsertRawListingParams{
		SourceID:         sourceID,
		SourceUrl:        snapshot.URL,
		SourceListingKey: snapshot.ListingKey,
	})
	if err != nil {
		return err
	}

	// checks if the current snapshot already exists
	rawDataHash := hash(snapshot.RawData)
	_, err = q.GetRawListingSnapshotByListingAndHash(l.ctx, database.GetRawListingSnapshotByListingAndHashParams{
		RawListingID: rawListing.ID,
		RawDataHash:  rawDataHash,
	})

	// if snapshot already exists, commits the transaction
	if err == nil {
		return tx.Commit(l.ctx)
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	// creates the snapshot
	_, err = q.CreateRawListingSnapshot(l.ctx, database.CreateRawListingSnapshotParams{
		RawListingID: rawListing.ID,
		RawDataHash:  rawDataHash,
		RawData:      snapshot.RawData,
	})
	if err != nil {
		return err
	}

	// updates the raw listing
	if err := q.MarkRawListingUpdated(l.ctx, rawListing.ID); err != nil {
		return err
	}

	// if previous queries works, commits the transaction
	if err := tx.Commit(l.ctx); err != nil {
		return err
	}

	return nil
}
