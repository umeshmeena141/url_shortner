package store

import (
	"database/sql"
	"fmt"
)

func createTableIfNotExists(db *sql.DB) {
	createTableSQL := `CREATE TABLE IF NOT EXISTS url_mappings (
		"id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
		"short_url" TEXT NOT NULL UNIQUE,
		"original_url" TEXT NOT NULL
	  );`
	fmt.Println("Create table url_mappings if not exists")
	_, err := db.Exec(createTableSQL)
	if err != nil {
		panic(err)
	}
}
