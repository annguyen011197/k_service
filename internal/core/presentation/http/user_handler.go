package http

import (
	"net/http"

	k_errors "github.com/annguyen011197/http_server/internal/core/domain/entities/errors"
	"github.com/annguyen011197/http_server/internal/core/domain/usecases" // Updated import path
	pm "github.com/annguyen011197/http_server/internal/core/presentation/models"
	"github.com/labstack/echo/v4"
)

type UserHandler struct {
	userUseCase usecases.UserUseCase
}

func NewUserHandler(userUseCase usecases.UserUseCase) *UserHandler {
	return &UserHandler{userUseCase: userUseCase}
}

// Register handles new user registration.
func (h *UserHandler) Register(c echo.Context) error {
	var req pm.RegisterRequest
	if err := BindAndValidate(c, &req); err != nil {
		return err
	}

	user, err := h.userUseCase.Register(c.Request().Context(), req.Email, req.Password, req.Name)
	if err != nil {
		// Assuming the use case returns a specific error for conflicts
		if err == k_errors.ErrUserExists {
			return echo.NewHTTPError(http.StatusConflict, "User with this email already exists")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to register user")
	}

	return c.JSON(http.StatusCreated, user)
}

// SignIn handles user authentication.
func (h *UserHandler) SignIn(c echo.Context) error {
	var req pm.SignInRequest
	if err := BindAndValidate(c, &req); err != nil {
		return err
	}

	token, err := h.userUseCase.SignIn(c.Request().Context(), req.Email, req.Password)
	if err != nil {
		// Assuming the use case returns a specific error for bad credentials
		if err == k_errors.ErrInvalidCredentials {
			return echo.NewHTTPError(http.StatusUnauthorized, "Invalid email or password")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to sign in")
	}

	return c.JSON(http.StatusOK, pm.SignInResponse{Token: token})
}

// Validate is a placeholder for the auth middleware logic.
func (h *UserHandler) Validate(c echo.Context) error {
	tokenString := c.Request().Header.Get("Authorization")
	if tokenString == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "Missing authorization token")
	}

	// Typically "Bearer <token>"
	if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
		tokenString = tokenString[7:]
	}

	user, err := h.userUseCase.ValidateToken(c.Request().Context(), tokenString)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "Invalid token")
	}

	c.Set("user", user)
	return nil
}

func (h *UserHandler) SignInWithApple(c echo.Context) error {
	var req pm.SignInWithAppleRequest
	if err := BindAndValidate(c, &req); err != nil {
		return err
	}
	return echo.NewHTTPError(http.StatusNotImplemented, "SignIn with Apple not implemented")
}

func (h *UserHandler) SignInGoogle(c echo.Context) error {

	return echo.NewHTTPError(http.StatusNotImplemented, "SignIn with Google not implemented")
}
