package model

import "time"

type Report struct {
	ID         string           `json:"id"`
	Filename   string           `json:"filename"`
	Rows       int64            `json:"rows"`
	Columns    int64            `json:"columns"`
	Missing    map[string]int64 `json:"missing"`
	Duplicates int64            `json:"duplicates"`
	Outliers   map[string]int64 `json:"outliers"`
	CreatedAt  time.Time        `json:"created_at"`
}
