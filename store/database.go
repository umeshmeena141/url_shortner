package store

import (
	"database/sql"
	"fmt"
	"sync"

	_ "github.com/mattn/go-sqlite3"
)

type DBDataStore struct {
	db    *sql.DB
	memDb *InMemoryDataStore
	mutex sync.RWMutex
}

func (ds *DBDataStore) Set(key, value string) {
	ds.mutex.Lock()
	defer ds.mutex.Unlock()
	fmt.Println("Inserting or updating key:", key, "with value:", value)
	insertSQL := `INSERT OR REPLACE INTO url_mappings (short_url, original_url) VALUES (?, ?);`
	ds.db.Exec(insertSQL, key, value)
	fmt.Println("Inserting or updating key in in memory database", key, "with value:", value)
	ds.memDb.Set(key, value)
}

func (ds *DBDataStore) Get(key string) (string, bool) {
	val, exists := ds.memDb.Get(key)
	if exists {
		fmt.Println("Found key in in memory database:", key, "with value:", val)
		return val, true
	}
	fmt.Println("Key not found in in memory database. Querying from SQL database for key:", key)
	ds.mutex.RLock()
	defer ds.mutex.RUnlock()
	findSql := `SELECT original_url FROM url_mappings WHERE short_url = ?;`
	row := ds.db.QueryRow(findSql, key)
	var value string
	err := row.Scan(&value)
	if err != nil {
		return "", false
	}
	return value, true
}

var dbStorage DBDataStore

func init() {
	db, err := sql.Open("sqlite3", "./url_shortener.db")
	if err != nil {
		panic(err)
	}
	dbStorage.db = db
	dbStorage.memDb = GetInMemoryDataStore()
	createTableIfNotExists(dbStorage.db)
}

func GetDBDataStore() *DBDataStore {
	return &dbStorage
}
