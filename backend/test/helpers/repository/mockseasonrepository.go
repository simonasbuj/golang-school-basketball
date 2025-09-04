package helpers

import (
	"context"
	"golang-school-basketball/internal/db/generated"
	"golang-school-basketball/internal/dto"
)


type MockSeasonRepository struct {}

func NewMockSeasonRepository() *MockSeasonRepository {
	return &MockSeasonRepository{}
}

func (s *MockSeasonRepository) CreateSeason(ctx context.Context, dto dto.CreateSeasonDTO) (*db.Season, error) {
	return &db.Season{
		ID: 1,
		Name: dto.Name,
		StartDate: dto.StartDate,
		EndDate: dto.EndDate,
	}, nil
}