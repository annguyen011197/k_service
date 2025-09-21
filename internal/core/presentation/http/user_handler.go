package http

import (
	"strings"

	"github.com/annguyen011197/http_server/internal/core/domain/usecases"
	"github.com/labstack/echo/v4"
)

type UserHandler struct {
	useCase usecases.ValidateUserUseCase
}

func NewUserHandler(uc usecases.ValidateUserUseCase) *UserHandler {
	return &UserHandler{
		useCase: uc,
	}
}

func (h *UserHandler) Validate(c echo.Context) error {
	token := c.Request().Header.Get("Authorization")
	if token == "" {
		return echo.ErrUnauthorized
	}
	idToken := strings.TrimPrefix(token, "Bearer ")
	user, err := h.useCase.Execute(idToken)
	if err != nil {
		return echo.ErrUnauthorized
	}
	c.Set("user", user)
	return nil
}
