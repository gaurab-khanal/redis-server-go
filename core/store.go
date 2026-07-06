package core

import (
	"time"

	"github.com/gaurab-khanal/redis-go/config"
)

var store map[string]*Obj

type Obj struct {
	Value     any
	ExpiresAt int64
}

func init() {
	store = make(map[string]*Obj)
}

func NewObj(value any, durationMs int64) *Obj {
	var expiresAt int64 = -1
	if durationMs > 0 {
		expiresAt = time.Now().UnixMilli() + durationMs
	}

	return &Obj{
		Value:     value,
		ExpiresAt: expiresAt,
	}
}

func Put(key string, ob *Obj) {

	if len(store) >= config.KeysLimit {
		evict()
	}

	store[key] = &Obj{
		Value:     ob.Value,
		ExpiresAt: ob.ExpiresAt,
	}
}

func Get(key string) *Obj {
	v := store[key]
	if v != nil {
		if v.ExpiresAt != -1 && v.ExpiresAt <= time.Now().UnixMilli() {
			delete(store, key)
			return nil
		}
	}

	return store[key]
}

func DELETE(key string) bool {
	if _, ok := store[key]; ok {
		delete(store, key)
		return true
	}

	return false
}
