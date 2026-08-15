package row

import "time"

type PageRow struct {
	ID string
	State string
	Priority int
	Enabled bool
	Tags map[string]string
	UpdatedAt time.Time
}

func (e PageRow) Clone() PageRow {
	out := e
	out.Tags = e.Tags
	return out
}

func (e *PageRow) AddTag(key, value string) {
	if e.Tags == nil { e.Tags = make(map[string]string) }
	e.Tags[key] = value
}
