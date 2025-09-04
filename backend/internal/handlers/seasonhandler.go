package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"

	"golang-school-basketball/internal/dto"
	"golang-school-basketball/internal/services"
)

type SeasonHandler struct {
	logger *zerolog.Logger
	s      *services.SeasonsService
}

func NewSeasonHandler(logger *zerolog.Logger, seasonsService *services.SeasonsService) *SeasonHandler {
	return &SeasonHandler{
		logger: logger,
		s:      seasonsService,
	}
}

func (h *SeasonHandler) HandleCreateSeason(ctx echo.Context) error {
	h.logger.Info().Msg("create new season triggered")

	var requestDto dto.CreateSeasonDTO
	if err := dto.ValidateDTO(ctx, &requestDto); err != nil {
		h.logger.Error().Err(err).Msg("payload error")
		return err
	}

	season, err := h.s.CreateSeason(ctx.Request().Context(), requestDto)
	if err != nil {
		h.logger.Error().Err(err).Msg("error while creating new season")
		return ctx.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": "error while creating new season",
		})
	}

	h.logger.Info().Msg("create new season handled")
	return ctx.JSON(http.StatusOK, map[string]interface{}{
		"message": "new season created succesfully",
		"season":  season,
	})
}
