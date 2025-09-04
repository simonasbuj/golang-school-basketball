package repository

import (
	"context"
	"golang-school-basketball/internal/db/generated"
	"golang-school-basketball/internal/dto"
)


type TeamRepository interface {
	CreateTeam(ctx context.Context, seasonID int32, dto dto.CreateTeamDTO) (*db.Team, error)
	GetTeamsBySeasonID(ctx context.Context, seasonID int32) (*[]db.Team, error)
	UpdateTeam(ctx context.Context, seasonID, teamID int32, dto dto.CreateTeamDTO) (*db.Team, error)
}


type teamRepository struct {
	q *db.Queries
}

func NewTeamRepository(q *db.Queries) *teamRepository {
	return &teamRepository{q: q}
}

func (r *teamRepository) CreateTeam(ctx context.Context, seasonID int32, dto dto.CreateTeamDTO) (*db.Team, error) {
	team, err := r.q.CreateTeam(ctx, db.CreateTeamParams{
		SeasonID: seasonID,
		Name: dto.Name,
	})
	if err != nil {
		return &db.Team{}, err
	}

	return &team, nil
}

func (r *teamRepository) GetTeamsBySeasonID(ctx context.Context, seasonID int32) (*[]db.Team, error) {
	teams, err := r.q.GetTeamsBySeasonID(ctx, seasonID)
	if err != nil {
		return &[]db.Team{}, err
	}

	return &teams, nil
}

func (r *teamRepository) UpdateTeam(ctx context.Context, seasonID, teamID int32, dto dto.CreateTeamDTO) (*db.Team, error) {
	updatedTeam, err := r.q.UpdateTeam(ctx, db.UpdateTeamParams{
		ID: teamID,
		SeasonID: seasonID,
		Name: dto.Name,
	})
	if err != nil {
		return &updatedTeam, err
	}

	return &updatedTeam, nil
}