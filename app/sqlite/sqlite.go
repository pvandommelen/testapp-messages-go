package sqlite

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

func OpenFile(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", path)
	return db, err
}
