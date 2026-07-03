package loader

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"github.com/jackc/pgx/v5"
)

// TODO: move this into a env var
const URL = "postgresql://user:pass@localhost:5432/raw"
// TODO: add log
// TODO: add tests
func connection(ctx context.Context) (*pgx.Conn, error) {
	conn, err := pgx.Connect(ctx, URL)

	if err != nil {
		return nil, err
	}

	return conn, nil
}

// TODO: add log
// TODO: add tests
func hash(data string) string {
	dataBytes := []byte(data)
	hashBytes := sha256.Sum256(dataBytes)

	return hex.EncodeToString(hashBytes[:])
}
