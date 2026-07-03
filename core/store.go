package core

import "time"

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
	store[key] = &Obj{
		Value:     ob.Value,
		ExpiresAt: ob.ExpiresAt,
	}
}

func Get(key string) *Obj {
	return store[key]
}
