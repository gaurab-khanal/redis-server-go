package core

import (
	"log"
	"time"
)

// TODO: optimize
// - Sampling
// - Unncessary iteration
func expireSample() float32 {
	var limit int = 20
	var expiredCount int = 0

	// assuming iteration of golang hash table is randomized
	for key, obj := range store {
		if obj.ExpiresAt != -1 {
			limit--
			// if the key is expired
			if obj.ExpiresAt <= time.Now().UnixMilli() {
				delete(store, key)
				expiredCount++
			}
		}

		// once we iterated to 20 keys that have some expiration set
		// break
		if limit == 0 {
			break
		}
	}

	return float32(expiredCount) / float32(20.0)

}

// Delete all the expired keys- active way
func DeleteExpiredKeys() {
	for {
		frac := expireSample()
		// if the sample had less than 25% keys expired
		// break the loop
		if frac < 0.25 {
			break
		}
	}

	log.Println("deleted the expired but undeleted keys are total ", len(store))
}
