package services

import (
	"context"
	db "golang-school-basketball/internal/db/generated"
	"golang-school-basketball/internal/dto"
	"golang-school-basketball/internal/repository"

	"github.com/rs/zerolog"
)


type TeamService struct {
	logger		*zerolog.Logger
	repo 		repository.TeamRepository
}

func NewTeamService(logger *zerolog.Logger, repo repository.TeamRepository) *TeamService {
	return &TeamService{
		logger: logger,
		repo:	repo,
	}
}

func (s *TeamService) CreateTeam(ctx context.Context, requestDto dto.CreateTeamDTO) (*db.Team, error) {
	s.logger.Info().Msg("CreateTeam in TeamService triggered...")

	team, err := s.repo.CreateTeam(ctx, requestDto)
	if err != nil {
		s.logger.Error().Err(err).Msg("failed to create new team")
		return &db.Team{}, err
	}

	s.logger.Info().Msg("new team has been created")
	return team, nil
}

func (s *TeamService) GetTeamsBySeasonID(ctx context.Context, seasonID int32) (*[]db.Team, error) {
	teams, err := s.repo.GetTeamsBySeasonID(ctx, seasonID)
	if err != nil {
		return teams, err
	}

	return teams, nil
}

func (s *TeamService) UpdateTeam(ctx context.Context, id int32, dto dto.CreateTeamDTO) (*db.Team, error) {
	updatedTeam, err := s.repo.UpdateTeam(ctx, id, dto)
	if err != nil {
		return updatedTeam, err
	}

	return updatedTeam, nil
}