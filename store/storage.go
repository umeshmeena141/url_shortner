package store

import (
	"sync"
)

type InMemoryDataStore struct {
	Data  map[string]string
	mutex sync.RWMutex
}

func (ds *InMemoryDataStore) Set(key, value string) {
	ds.mutex.Lock()
	defer ds.mutex.Unlock()
	ds.Data[key] = value
}

func (ds *InMemoryDataStore) Get(key string) (string, bool) {
	ds.mutex.RLock()
	defer ds.mutex.RUnlock()
	value, exists := ds.Data[key]
	return value, exists
}

var storage = InMemoryDataStore{
	Data: make(map[string]string),
}

func GetInMemoryDataStore() *InMemoryDataStore {
	return &storage
}
