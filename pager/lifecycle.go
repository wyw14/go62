package pager

import (
	"time"
	"example.com/go62/index"
)

func Expire(store *index.Store, cutoff time.Time) int { return store.DeleteBefore(cutoff) }
