package validate

import (
	"net/http"

	"github.com/annguyen011197/http_server/internal/core"
	models "github.com/annguyen011197/http_server/internal/core/domain/entities"
	presentation_models "github.com/annguyen011197/http_server/internal/core/presentation/models"
	"github.com/labstack/echo/v4"
)

func Validate(e echo.Context, u *models.User) error {
	return e.JSON(200, u)
}

func GenerateImage(e echo.Context, c core.Container, u *models.User) error {
	validateRateLimitUseCase := c.NewValidateRateLimitUseCase()
	isAllowed, err := validateRateLimitUseCase.Execute(*u, "generate-image")
	if err != nil {
		return e.JSON(http.StatusInternalServerError, presentation_models.ServerErrorResponse{
			Code:    presentation_models.ErrInternal,
			Message: err.Error(),
		})
	}

	if !isAllowed {
		return e.JSON(http.StatusTooManyRequests, presentation_models.ServerErrorResponse{
			Code:    presentation_models.ErrRateLimit,
			Message: "Rate limit exceeded",
		})
	}

	textToImageHandler := c.NewTextToImageHandler()
	if error := textToImageHandler.GenerateImage(e, u); error != nil {
		return error
	}
	return nil
}
