package dto

import (
	"fmt"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)



func ValidateDTO(ctx echo.Context, dto interface{}) error {
	if err := ctx.Bind(dto); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("invalid payload: %v", err))
	}

	if err := validator.New().Struct(dto); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("payload validation failed: %v", err))
	}

	return nil
}