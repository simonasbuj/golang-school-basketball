package services_test

import (
	"context"
	"testing"
	"time"

	db "golang-school-basketball/internal/db/generated"
	"golang-school-basketball/internal/dto"
	"golang-school-basketball/internal/services"
	helpers "golang-school-basketball/test/helpers/repository"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/suite"
)


type SeasonServiceTestSuite struct {
	suite.Suite

	service		*services.SeasonsService
}

func (suite *SeasonServiceTestSuite) SetupTest() {
	logger := zerolog.Nop()
	mockRepo := helpers.NewMockSeasonRepository()

	suite.service = services.NewSeasonService(&logger, mockRepo)

}

func (suite *SeasonServiceTestSuite) TestSeasonServiceCreateSeason() {
	inputSeasonName := "2025-2026 Season"
	inputStartDate := time.Date(2025, 9, 1, 0, 0, 0, 0, time.UTC)
	inputEndDate := time.Date(2026, 5, 31, 0, 0, 0, 0, time.UTC)
	inputDto := dto.CreateSeasonDTO{
		Name: inputSeasonName,
		StartDate: inputStartDate,
		EndDate: inputEndDate,
	}

	season, err := suite.service.CreateSeason(context.Background(), inputDto)

	suite.NoError(err)
	suite.Equal(season, &db.Season{
		ID: 1, 
		Name: inputSeasonName, 
		StartDate: inputStartDate, 
		EndDate: inputEndDate,
	})
}


func TestSeasonServiceTestSuite(t *testing.T) {
	suite.Run(t, new(SeasonServiceTestSuite))
}
