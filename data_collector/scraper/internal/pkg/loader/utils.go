package loader

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"github.com/jackc/pgx/v5"
)

const URL = "postgresql://user:pass@localhost:5432/raw"

func connection(ctx context.Context) (*pgx.Conn, error) {
	conn, err := pgx.Connect(ctx, URL)

	if err != nil {
		panic(err)
	}

	return conn, nil
}

func hash(data string) string {
	dataBytes := []byte(data)
	hashBytes := sha256.Sum256(dataBytes)

	return hex.EncodeToString(hashBytes[:])
}
