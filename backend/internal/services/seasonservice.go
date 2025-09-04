package services

import (
	"context"
	"golang-school-basketball/internal/db/generated"
	"golang-school-basketball/internal/dto"
	"golang-school-basketball/internal/repository"

	"github.com/rs/zerolog"
)


type SeasonsService struct {
	logger 	*zerolog.Logger
	repo 	repository.SeasonRepository
}

func NewSeasonService(logger *zerolog.Logger, repo repository.SeasonRepository) *SeasonsService {
	return &SeasonsService{
		logger: logger,
		repo:	repo,
	}
}

func (s *SeasonsService) CreateSeason(ctx context.Context, createSeasonDto dto.CreateSeasonDTO) (*db.Season, error) {
	s.logger.Info().Msg("CreateSeason in SeasonService triggered...")

	season, err := s.repo.CreateSeason(ctx, createSeasonDto)
	if err != nil {
		return &db.Season{}, err
	}

	s.logger.Info().Msg("CreateSeason in SeasonService finished")
	return season, nil
}