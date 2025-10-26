package app1

import (
	"github.com/annguyen011197/http_server/internal/apis/validate"
	"github.com/annguyen011197/http_server/internal/core"
	models "github.com/annguyen011197/http_server/internal/core/domain/entities"
	"github.com/annguyen011197/http_server/internal/core/presentation/http"
	"github.com/labstack/echo/v4"
)

func App1Route(e *echo.Echo, container *core.Container) {
	userHandler := container.NewUserHandler()

	// Authentication routes
	e.POST("/register", userHandler.Register)
	e.POST("/sign-in", userHandler.SignIn)

	app1 := e.Group("/app1")
	app1.Use(authMiddleware(userHandler))
	app1.GET("", WithProtected(validate.Validate))
	app1.POST("/generate-image", WithProtected(func(c echo.Context, user *models.User) error {
		return validate.GenerateImage(c, *container, user)
	}))
}

type ProtectedHandler func(c echo.Context, user *models.User) error

func WithProtected(handler ProtectedHandler) echo.HandlerFunc {
	return func(c echo.Context) error {
		user := c.Get("user").(*models.User)
		return handler(c, user)
	}
}

func authMiddleware(userHandler *http.UserHandler) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			err := userHandler.Validate(c)
			if err != nil {
				return err
			}
			return next(c)
		}
	}
}
