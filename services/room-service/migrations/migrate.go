package migrations

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed 000001_create_room_tables.up.sql
var roomSchema string

func Apply(ctx context.Context, pool *pgxpool.Pool) error {
	if _, err := pool.Exec(ctx, roomSchema); err != nil {
		return fmt.Errorf("apply room migration: %w", err)
	}
	return nil
}
