package driver

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

func InitDB(dbMode string, dbUrl string) *sql.DB {
	db, err := sql.Open(dbMode, dbUrl)
	if err != nil {
		panic(err)
	}
	if err = db.Ping(); err != nil {
		panic(err)
	}
	return db
}
