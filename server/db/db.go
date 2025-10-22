package db

import (
	"database/sql"

	_ "github.com/tursodatabase/libsql-client-go/libsql"
)

type Database struct {
	db *sql.DB
}

func OpenDb(dsn string) (*Database, error) {
	db, err := sql.Open("libsql", dsn)
	if err != nil {
		return nil, err
	}

	return &Database{db: db}, nil
}

func (d *Database) CloseDb() {
	d.db.Close()
}

func (d *Database) GetDb() *sql.DB {
	return d.db
}
