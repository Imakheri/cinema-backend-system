package repository

import (
	"backend-initial-scafolding/internal/domain/entities"
	"backend-initial-scafolding/internal/domain/gateway"
)

type MovieRepository struct {
	db *Database
}

func NewMoviesRepository(db *Database) gateway.MovieRepository {
	return &MovieRepository{
		db: db,
	}
}

func (mr *MovieRepository) GetMovies() ([]entities.Movie, error) {
	return []entities.Movie{}, nil
}
