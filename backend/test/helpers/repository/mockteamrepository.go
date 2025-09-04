package helpers

import (
	"context"
	"golang-school-basketball/internal/db/generated"
	"golang-school-basketball/internal/dto"
)


type MockTeamRepository struct {}

func NewMockTeamRepository() *MockTeamRepository {
	return &MockTeamRepository{}
}

func (s *MockTeamRepository) CreateTeam(ctx context.Context, seasonID int32, dto dto.CreateTeamDTO) (*db.Team, error) {
	return &db.Team{
		ID: 1,
		SeasonID: seasonID,
		Name: dto.Name,
	}, nil
}

func (s *MockTeamRepository) GetTeamsBySeasonID(ctx context.Context, seasonID int32) (*[]db.Team, error) {
	return &[]db.Team{
		{
			ID: 1,
			SeasonID: seasonID,
			Name: "team one",
		},
		{
			ID: 2,
			SeasonID: seasonID,
			Name: "team two",
		},
	}, nil
}

func (r *MockTeamRepository) UpdateTeam(ctx context.Context, seasonID, teamID int32, dto dto.CreateTeamDTO) (*db.Team, error) {
	updatedTeam := &db.Team{
		ID: teamID,
		SeasonID: seasonID,
		Name: dto.Name,
	}

	return updatedTeam, nil
}