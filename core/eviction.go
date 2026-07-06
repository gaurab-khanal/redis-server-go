package core

// evicts the first key it found while itering the map
// TODO: Make it efficient by doing through sampling
func evictFirst() {
	for k := range store {
		delete(store, k)
		return
	}
}

func evict() {
	evictFirst()
}
