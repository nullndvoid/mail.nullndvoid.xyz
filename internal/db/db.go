package db

import (
	"database/sql"
	"embed"

	"github.com/pkg/errors"

	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Initialises the database according to schema, returning any errors.
func InitSchema(conn *sql.DB) error {
	goose.SetBaseFS(migrations)
	if err := goose.SetDialect("sqlite3"); err != nil {
		return errors.Wrap(err, "Migrations could not be applied for sqlite3")
	}

	return goose.Up(conn, "migrations")
}
