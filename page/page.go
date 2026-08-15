package page

import "time"

type Item struct {
	ID      string
	Created time.Time
}
type Cursor struct {
	Created time.Time
	ID      string
}

func After(items []Item, c Cursor) []Item {
	out := []Item{}
	for _, x := range items {
		if x.Created.After(c.Created) || (x.Created.Equal(c.Created) && x.ID > c.ID) {
			out = append(out, x)
		}
	}
	return out
}
