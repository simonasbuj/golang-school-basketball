package handlers

import (
	"fmt"
	"strconv"

	"github.com/labstack/echo/v4"
)

func getIntParam(ctx echo.Context, name string) (int, error) {
    valStr := ctx.Param(name)
    val, err := strconv.Atoi(valStr)
    if err != nil {
        return 0, fmt.Errorf("%s must be an integer", name)
    }
    return val, nil
}