package gateway

import "backend-initial-scafolding/internal/domain/entities"

type MovieRepository interface {
	GetMovies() ([]entities.Movie, error)
}
