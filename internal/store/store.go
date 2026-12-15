package store

import (
	"errors"
	"sync"
	"time"
)

type Data struct {
	value      string
	expiration time.Time
}

type KVStore struct {
	mu   sync.RWMutex
	data map[string]Data
}

func NewKVStore() *KVStore {
	return &KVStore{
		data: make(map[string]Data),
	}
}

func (kv *KVStore) SET(key string, val string, TTL time.Duration) {
	kv.mu.Lock()
	defer kv.mu.Unlock()
	kv.data[key] = Data{
		value:      val,
		expiration: time.Now().Add(TTL),
	}
}

func (kv *KVStore) GET(key string) (string, error) {
	kv.mu.RLock()

	val, ok := kv.data[key]
	if !ok {
		kv.mu.RUnlock()
		return "", errors.New("key not found")
	}

	//key not expired
	if val.expiration.IsZero() || time.Now().Before(val.expiration) {
		kv.mu.RUnlock()
		return val.value, nil
	}

	//key expired
	kv.mu.RUnlock()
	kv.mu.Lock()

	current, ok := kv.data[key]
	if !ok {
		kv.mu.Unlock()
		return "", errors.New("key not found")
	}
	if !current.expiration.IsZero() &&
		!time.Now().Before(current.expiration) {
		delete(kv.data, key)
		kv.mu.Unlock()
		return "", errors.New("key expired")
	}
	value := current.value

	kv.mu.Unlock()
	return value, nil

}

func (kv *KVStore) Delete(key string) error {
	defer kv.mu.Lock()
	_, exists := kv.data[key]
	if !exists {
		return errors.New("key not found")
	}
	delete(kv.data, key)
	return nil
}
