package main

import (
	"context"
	"os"
	"database/sql"
	_ "github.com/lib/pq"

	"golang-school-basketball/config"
	"golang-school-basketball/internal"
	"golang-school-basketball/internal/db/generated"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"
)


func main() {

	logger := zerolog.New(os.Stdout)
	echo := echo.New()

	cfg, err := config.LoadConfig("local.yml", &logger)
	if err != nil {
		logger.Error().Err(err).Msg("failed to load config")
		return
	}
	loggerWithContextFields := addContextFieldsToLogger(&logger, &cfg)

	
	conn, err := sql.Open("postgres", "postgres://postgres:postgres@localhost:5432/bball?sslmode=disable")
	if err != nil {
		loggerWithContextFields.Error().Err(err).Msg("failed to connect to database")
		return
	}
	queries := db.New(conn)

	
	loggerWithContextFields.Info().Msg("Starting up the app...")

	app := internal.NewApp(context.Background(), cfg, loggerWithContextFields, echo, queries)
	err = app.Start()
	if err != nil {
		logger.Error().Err(err).Msg("failed to start the app")
	}
}

func addContextFieldsToLogger(logger *zerolog.Logger, cfg *config.Config) *zerolog.Logger {
	loggerWithContext := logger.With().
		Str("app_version", cfg.AppVersion).
		Str("http_port", cfg.HTTP.Port).
		Logger()

	return &loggerWithContext
}