-- name: ListListingSources :many
SELECT * FROM listing_sources;

-- name: GetRawListingSnapshotByListingAndHash :one
-- NOTE: check if this is properly using the indexes
SELECT * FROM raw_listing_snapshots
WHERE raw_listing_id = $1 AND raw_data_hash = $2
LIMIT 1;

-- name: CreateRawListingSnapshot :one
INSERT INTO raw_listing_snapshots(
  raw_listing_id, raw_data_hash, raw_data
) VALUES (
  $1, $2, $3
)
RETURNING *;

-- name: UpsertRawListing :one
INSERT INTO raw_listings(
  source_id, source_url, source_listing_key
) VALUES (
  $1, $2, $3
)
ON CONFLICT (source_id, source_listing_key)
DO UPDATE SET
  last_seen_at = NOW()
RETURNING *;

-- name: MarkRawListingUpdated :exec
UPDATE raw_listings
SET updated_at = NOW()
WHERE id = $1;
