package repositories

import models "github.com/annguyen011197/http_server/internal/core/domain/entities"

type AuthenticatorRepository interface {
	Validate(token string) (*models.Authenticated, error)
}

type UserRepository interface {
	FindOrCreate(auth *models.Authenticated) (*models.User, error)
}
