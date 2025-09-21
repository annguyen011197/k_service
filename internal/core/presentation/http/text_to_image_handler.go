package http

import (
	"log/slog"

	models "github.com/annguyen011197/http_server/internal/core/domain/entities"
	"github.com/annguyen011197/http_server/internal/core/domain/repositories"
	p_models "github.com/annguyen011197/http_server/internal/core/presentation/models"
	"github.com/labstack/echo/v4"
)

type TextToImageHandler struct {
	aiRepo repositories.AIRepository
}

func NewTextToImageHandler(aiRepo repositories.AIRepository) *TextToImageHandler {
	return &TextToImageHandler{
		aiRepo: aiRepo,
	}
}

func (h *TextToImageHandler) GenerateImage(c echo.Context, user *models.User) error {
	rq := new(p_models.TextToImageRequest)
	if err := BindAndValidate(c, rq); err != nil {
		return err
	}

	slog.Info("Received text-to-image request", "user", user.ID, "request", rq)

	// Here you would add the logic to generate the image based on the request data.
	// For example, you might call an image generation service or library.
	url, err := h.aiRepo.TextToImage(rq.Text, rq.Width, rq.Height, rq.Style)
	if err != nil {
		return err
	}
	// Assuming the image generation is successful, you would return the image URL or data.
	c.JSON(200, map[string]string{
		"message":   "Image generated successfully",
		"image_url": url,
		// "image_url": "http://example.com/generated_image.png", // Example field
	})
	return nil
}

func BindAndValidate(c echo.Context, req interface{}) error {
	if err := c.Bind(req); err != nil {
		return err
	}
	if err := c.Validate(req); err != nil {
		return err
	}
	return nil
}
