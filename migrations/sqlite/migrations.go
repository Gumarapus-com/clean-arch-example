package main

import (
	"fmt"
	"os"
	"path/filepath"

	"clean_arch_starter/driver"
)

func main() {
	db := driver.NewDB("sqlite3", "sqlite.db")
	// Current directory
	pwd, _ := os.Getwd()

	// Load and run the migration query
	for _, query_file := range []string{"apikey.sql", "todo.sql", "user.sql"} {
		path := filepath.Join(pwd, "migrations/sqlite", query_file)
		content, err := os.ReadFile(path)
		if err != nil {
			panic(err)
		}
		_, err = db.Exec(string(content))
		if err != nil {
			panic(err)
		}

		fmt.Printf("Migration file executed successfully: %s\n", query_file)
	}
}
