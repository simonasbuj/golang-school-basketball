package internal

import (
	"context"
	"fmt"
	"golang-school-basketball/config"
	"golang-school-basketball/internal/db/generated"
	"golang-school-basketball/internal/handlers"
	"golang-school-basketball/internal/repository"
	"golang-school-basketball/internal/server"
	"golang-school-basketball/internal/services"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"
)


type App struct {
	cfg 		config.Config
	logger 		*zerolog.Logger
	echo 		*echo.Echo
	server 		*server.Server
	queries  	*db.Queries
}

func NewApp(
	ctx 		context.Context,
	cfg			config.Config,
	logger 		*zerolog.Logger,
	echo 		*echo.Echo,
	queries 	*db.Queries,
) *App {

	// dependency injections
	seasonRepository := repository.NewSeasonRepository(queries)
	seasonService := services.NewSeasonService(logger, seasonRepository)

	teamRepository := repository.NewTeamRepository(queries)
	teamService := services.NewTeamService(logger, teamRepository)

	sh := handlers.NewSeasonHandler(logger, seasonService)
	th := handlers.NewTeamHandler(logger, teamService)

	server := server.New(echo, sh, th)

	return &App{
		cfg: 	cfg,
		logger: logger,
		echo:	echo,
		server:	server,
	}
}


func (a *App) Start() error {
	// register routes
	a.echo.GET("/v1/health", handleHealth)

	a.server.RegisterRoutes()

	a.logger.Info().Msgf("Starting on port: %s", a.cfg.HTTP.Port)

	err := a.echo.Start(fmt.Sprintf(":%s", a.cfg.HTTP.Port))
	if err != nil {
		return fmt.Errorf("failed to start the app: %w", err)
	}

	return nil
}

func handleHealth(ctx echo.Context) error {
	return ctx.String(http.StatusOK, "ping me again, boi, I dare you")
}

