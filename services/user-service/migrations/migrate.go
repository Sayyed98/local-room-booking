package migrations

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed 000001_create_identity_tables.up.sql
var identitySchema string

func Apply(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, identitySchema)
	if err != nil {
		return fmt.Errorf("apply identity migration: %w", err)
	}
	return nil
}
