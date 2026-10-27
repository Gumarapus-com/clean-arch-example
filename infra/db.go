package db

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

type Mode int

const (
	UseSQLite Mode = iota
	UsePostgresQL
	UseMySQL
)

var DBMode Mode

/*
 * dbUrl Example:
 * - sqlite:///./test.db
 * - sqlite3:///:memory:
 * - mysql://user:pass@tcp(localhost:3306)/dbname
 * - postgres://user:pass@tcp(localhost:5432)/dbname
 */
func setDBMode(dbUrl string) error {
	parsed, err := url.Parse(dbUrl)
	println(parsed.Scheme)
	if err != nil {
		return errors.Join(errors.New("unknown database driver"), err)
	}

	scheme := strings.ToLower(parsed.Scheme)

	switch scheme {
	case "", "sqlite", "sqlite3":
		DBMode = UseSQLite
	case "mysql":
		DBMode = UseMySQL
	case "postgres", "postgresql":
		DBMode = UsePostgresQL
	default:
		return fmt.Errorf("unknown database driver: %s", scheme)
	}
	return nil
}

func GetDB(dbUrl string) *sql.DB {
	err := setDBMode(dbUrl)
	if err != nil {
		panic(err)
	}

	var dbMode string

	switch DBMode {
	case UseMySQL:
		dbMode = "mysql"
	case UsePostgresQL:
		dbMode = "postgres"
	case UseSQLite:
		dbMode = "sqlite3"
	}

	db, err := sql.Open(dbMode, dbUrl)
	if err != nil {
		panic(err)
	}
	if err = db.Ping(); err != nil {
		panic(err)
	}
	return db
}
