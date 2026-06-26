-- name: GetRawListingSnapshotByHash :one
SELECT * FROM raw_listing_snapshots
WHERE raw_data_hash = $1 LIMIT 1;

-- name: CreateRawListingSnapshot :one
INSERT INTO raw_listing_snapshots(
  raw_listing_id, raw_data_hash, raw_data
) VALUES (
  $1, $2, $3
)
RETURNING *;

-- name: CreateRawListing :one
INSERT INTO raw_listings(
  source_url, source_listing_key
) VALUES (
  $1, $2
)
RETURNING *;

-- name: UpdateRawListing :exec
UPDATE raw_listings
  set last_seen_at = COALESCE($2, last_seen_at),
  updated_at = COALESCE($3, updated_at),
  source_url = COALESCE($4, source_url),
  source_listing_key = COALESCE($5, source_listing_key)

WHERE id = $1;

