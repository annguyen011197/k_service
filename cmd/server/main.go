package main

import (
	"context"
	"log/slog"
	"net/http"

	firebase "firebase.google.com/go"
	"github.com/annguyen011197/http_server/internal/apis"
	"github.com/annguyen011197/http_server/internal/core"
	presentation_models "github.com/annguyen011197/http_server/internal/core/presentation/models"
	"github.com/go-playground/validator"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"google.golang.org/api/option"
)

type CustomValidator struct {
	validator *validator.Validate
}

func (cv *CustomValidator) Validate(i interface{}) error {
	if err := cv.validator.Struct(i); err != nil {
		apiError := presentation_models.ServerErrorResponse{
			Code:    presentation_models.ErrInvalidRequest,
			Message: "Invalid request \n " + err.Error(),
		}

		return echo.NewHTTPError(http.StatusBadRequest, apiError)
	}
	return nil
}

func main() {
	ctx := context.Background()
	opt := option.WithCredentialsFile("./internal/resources/service_account.json")
	app, err := firebase.NewApp(ctx, nil, opt)

	if err != nil {
		slog.Error("Failed to create Firebase app", "error", err)
	}

	authClient, err := app.Auth(ctx)
	if err != nil {
		slog.Error("Failed to get Firebase Auth client", "error", err)
	}

	slog.Debug("Firebase Auth client initialized", "client", authClient)

	// Dependency Injection can be done here
	container := core.NewContainer(authClient)
	// Start Echo server

	e := echo.New()

	e.Validator = &CustomValidator{validator: validator.New()}
	e.Use(middleware.Logger())
	e.Use(middleware.CORS())

	apis.ProtectedRoute(e, container)

	if err := e.Start(":8080"); err != nil && err != http.ErrServerClosed {
		slog.Error("Failed to start server", "error", err)
	}
}
