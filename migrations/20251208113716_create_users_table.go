package migrations

import (
	"context"
	"database/sql"

	_ "github.com/jackc/pgx/v5"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationContext(upCreateUsersTable, downCreateUsersTable)
}

func upCreateUsersTable(ctx context.Context, tx *sql.Tx) error {
	sql := `
	CREATE TABLE users (
		username varchar NOT NULL,
		user_id varchar NOT NULL,
		created TIMESTAMP NOT NULL
	);
	`
	_, err := tx.ExecContext(ctx, sql)
	return err
}

func downCreateUsersTable(ctx context.Context, tx *sql.Tx) error {
	// This code is executed when the migration is rolled back.
	return nil
}
