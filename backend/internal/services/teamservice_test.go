package services_test

import (
	"context"
	"testing"

	db "golang-school-basketball/internal/db/generated"
	"golang-school-basketball/internal/dto"
	"golang-school-basketball/internal/services"
	helpers "golang-school-basketball/test/helpers/repository"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/suite"
)


type TeamServiceTestSuite struct {
	suite.Suite

	service		*services.TeamService
}

func (suite *TeamServiceTestSuite) SetupTest() {
	logger := zerolog.Nop()
	mockRepo := helpers.NewMockTeamRepository()

	suite.service = services.NewTeamService(&logger, mockRepo)

}

func (suite *TeamServiceTestSuite) TestTeamServiceCreateTeam() {
	inputSeasonID := int32(1)
	inputTeamName := "my team"
	inputDto := dto.CreateTeamDTO{
		Name: inputTeamName,
	}

	season, err := suite.service.CreateTeam(context.Background(), inputSeasonID, inputDto)

	suite.NoError(err)
	suite.Equal(season, &db.Team{
		ID: 1, 
		SeasonID: inputSeasonID,
		Name: inputTeamName,
	})
}

func (suite *TeamServiceTestSuite) TestTeamServiceGetTeamsBySeasonID() {
	inputSeasonID := int32(1)

	teams, err := suite.service.GetTeamsBySeasonID(context.Background(), inputSeasonID)

	suite.NoError(err)
	suite.Equal(teams, &[]db.Team{
		{
			ID: 1,
			SeasonID: inputSeasonID,
			Name: "team one",
		},
		{
			ID: 2,
			SeasonID: inputSeasonID,
			Name: "team two",
		},
	})
}

func (suite *TeamServiceTestSuite) TestTeamServiceUpdateTeam() {
	inputSeasonID := int32(6)
	inputTeamID := int32(12)
	inputTeamName := "updated team name"
	inputDto := dto.CreateTeamDTO{
		Name: inputTeamName,
	}

	updatedTeam, err := suite.service.UpdateTeam(context.Background(), inputSeasonID, inputTeamID, inputDto)

	suite.NoError(err)
	suite.Equal(updatedTeam, &db.Team{
		ID: inputTeamID,
		SeasonID: inputSeasonID,
		Name: inputTeamName,
	})
}

func TestTeamServiceTestSuite(t *testing.T) {
	suite.Run(t, new(TeamServiceTestSuite))
}
