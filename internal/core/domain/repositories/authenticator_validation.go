package repositories

import (
	"context"

	models "github.com/annguyen011197/http_server/internal/core/domain/entities"
)

type AuthenticatorRepository interface {
	Validate(ctx context.Context, token string) (*models.Authenticated, error)
}

type UserRepository interface {
	FindOrCreate(ctx context.Context, auth *models.Authenticated) (*models.User, error)
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	Create(ctx context.Context, email string, password string, name string) (*models.User, error)
}
