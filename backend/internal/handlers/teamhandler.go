package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"golang-school-basketball/internal/dto"
	"golang-school-basketball/internal/services"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"
)

type TeamHandler struct {
	logger *zerolog.Logger
	s      *services.TeamService
}

func NewTeamHandler(logger *zerolog.Logger, teamsService *services.TeamService) *TeamHandler {
	return &TeamHandler{
		logger: logger,
		s:      teamsService,
	}
}

func (h *TeamHandler) HandleCreateTeam(ctx echo.Context) error {
	h.logger.Info().Msg("create new team triggered")

	seasonID, err := getIntParam(ctx, "seasonID")
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid season ID, it should be an integer"})
	}

	var requestDto dto.CreateTeamDTO
	if err := dto.ValidateDTO(ctx, &requestDto); err != nil {
		h.logger.Error().Err(err).Msg("payload error")
		return err
	}

	team, err := h.s.CreateTeam(ctx.Request().Context(), int32(seasonID), requestDto)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": "error while creating new team",
		})
	}

	h.logger.Info().Msg("create new team handled")
	return ctx.JSON(http.StatusOK, map[string]interface{}{
		"message": "new team created succesfully",
		"team":    team,
	})
}

func (h *TeamHandler) HandleGetTeams(ctx echo.Context) error {
	seasonIDStr := ctx.Param("seasonID")
	seasonID, err := strconv.Atoi(seasonIDStr)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid season ID, it should be an integer"})
	}

	localLogger := h.logger.With().Int("season_id", seasonID).Logger()

	localLogger.Info().Msg("get teams triggered")

	teams, err := h.s.GetTeamsBySeasonID(ctx.Request().Context(), int32(seasonID))
	if err != nil {
		localLogger.Error().Err(err).Msg("error while getting a list of teams")
		return ctx.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": fmt.Sprintf("error while getting a list of teams %d", seasonID),
		})
	}

	localLogger.Info().Msg("getting a list of teams handled")
	return ctx.JSON(http.StatusOK, map[string]interface{}{
		"message": fmt.Sprintf("teams fetched for season_id: %d", seasonID),
		"teams":   teams,
	})

}

func (h *TeamHandler) HandleUpdateTeam(ctx echo.Context) error {
	h.logger.Info().Msg("updating team")

	seasonID, err := getIntParam(ctx, "seasonID")
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid season ID, it should be an integer"})
	}

	teamID, err := getIntParam(ctx, "teamID")
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid team ID, it should be an integer"})
	}

	var requestDto dto.CreateTeamDTO
	if err := dto.ValidateDTO(ctx, &requestDto); err != nil {
		h.logger.Error().Err(err).Msg("payload error")
		return err
	}

	updatedTeam, err := h.s.UpdateTeam(ctx.Request().Context(), int32(seasonID), int32(teamID), requestDto)
	if err != nil {
		h.logger.Error().Err(err).Msg("failed to update team")
		return ctx.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": "failed to update team",
		})
	}

	h.logger.Info().Msg("team updated")
	return ctx.JSON(http.StatusOK, map[string]interface{}{
		"message": "team updated succesfully",
		"teamm":   updatedTeam,
	})
}
