package usecase

import (
	"backend-initial-scafolding/internal/domain/entities"
	"backend-initial-scafolding/internal/domain/gateway"
)

type GetMoviesUseCase interface {
	Exec() ([]entities.Movie, error)
}

type getMoviesUseCase struct {
	moviesRepository gateway.MovieRepository
}

func NewGetMoviesUseCase(moviesRepository gateway.MovieRepository) GetMoviesUseCase {
	return &getMoviesUseCase{
		moviesRepository: moviesRepository,
	}
}

func (gmu *getMoviesUseCase) Exec() ([]entities.Movie, error) {
	movies, err := gmu.moviesRepository.GetMovies()
	if err != nil {
		return []entities.Movie{}, err
	}
	return movies, nil
}
