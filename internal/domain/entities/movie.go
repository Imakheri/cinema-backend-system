package entities

import "time"

type Movie struct {
	ID        uint
	Title     string
	Synopsis  string
	Duration  int
	PosterURL string
	Genre     string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}
