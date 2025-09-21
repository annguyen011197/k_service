package validate

import (
	"github.com/annguyen011197/http_server/internal/core"
	models "github.com/annguyen011197/http_server/internal/core/domain/entities"
	"github.com/labstack/echo/v4"
)

func Validate(e echo.Context, u *models.User) error {
	return e.JSON(200, u)
}

func GenerateImage(e echo.Context, c core.Container, u *models.User) error {
	textToImageHandler := c.NewTextToImageHandler()
	if error := textToImageHandler.GenerateImage(e, u); error != nil {
		return error
	}
	return nil
}
