package core

import (
	"time"

	"github.com/gaurab-khanal/redis-go/config"
)

var store map[string]*Obj

func init() {
	store = make(map[string]*Obj)
}

func NewObj(value any, durationMs int64, oType uint8, oEnc uint8) *Obj {
	var expiresAt int64 = -1
	if durationMs > 0 {
		expiresAt = time.Now().UnixMilli() + durationMs
	}

	return &Obj{
		Value:        value,
		TypeEncoding: oType | oEnc,
		ExpiresAt:    expiresAt,
	}
}

func Put(key string, ob *Obj) {

	if len(store) >= config.KeysLimit {
		evict()
	}

	store[key] = ob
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
