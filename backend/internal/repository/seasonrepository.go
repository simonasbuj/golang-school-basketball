package repository

import (
	"context"
	"golang-school-basketball/internal/db/generated"
	"golang-school-basketball/internal/dto"
)


type SeasonRepository interface {
	CreateSeason(ctx context.Context, dto dto.CreateSeasonDTO) (*db.Season, error)
}


type seasonRepository struct {
	q *db.Queries
}

func NewSeasonRepository(q *db.Queries) *seasonRepository {
	return &seasonRepository{q: q}
}

func (r *seasonRepository) CreateSeason(ctx context.Context, dto dto.CreateSeasonDTO) (*db.Season, error) {
	season, err := r.q.CreateSeason(ctx, db.CreateSeasonParams{
		Name: dto.Name,
		StartDate: dto.StartDate,
		EndDate: dto.EndDate,
	})
	if err != nil {
		return &db.Season{}, err
	}

	return &season, nil
}