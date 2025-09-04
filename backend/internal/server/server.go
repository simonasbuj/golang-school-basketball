package server

import (
	"golang-school-basketball/internal/handlers"

	"github.com/labstack/echo/v4"
)


type Server struct {
	echo 			*echo.Echo
	seasonsHandler 	*handlers.SeasonHandler
	teamsHandler 	*handlers.TeamHandler
	
}

func New(echo *echo.Echo, seasonsHandler *handlers.SeasonHandler, teamsHandler *handlers.TeamHandler) *Server {
	return &Server{
		echo: echo,
		seasonsHandler: seasonsHandler,
		teamsHandler: teamsHandler,
	}
}


func (s *Server) RegisterRoutes() {
	seasonsAPI := s.echo.Group("api/seasons")
	{
		seasonsAPI.POST("", s.seasonsHandler.HandleCreateSeason)
		seasonsAPI.GET("/:seasonID/teams", s.teamsHandler.HandleGetTeams)
	}

	teamsAPI := seasonsAPI.Group("/:seasonID/teams")
	{
		teamsAPI.POST("", s.teamsHandler.HandleCreateTeam)
		teamsAPI.PUT("/:teamID", s.teamsHandler.HandleUpdateTeam)
	}
}