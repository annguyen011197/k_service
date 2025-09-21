package usecases

import (
	models "github.com/annguyen011197/http_server/internal/core/domain/entities"
	rp "github.com/annguyen011197/http_server/internal/core/domain/repositories"
)

type ValidateUserUseCase struct {
	AuthenticatorRepo rp.AuthenticatorRepository
	UserRepo          rp.UserRepository
}

func NewValidateUserUseCase(authRepo rp.AuthenticatorRepository, userRepo rp.UserRepository) ValidateUserUseCase {
	return ValidateUserUseCase{
		AuthenticatorRepo: authRepo,
		UserRepo:          userRepo,
	}
}

func (uc *ValidateUserUseCase) Execute(token string) (*models.User, error) {
	authModel, err := uc.AuthenticatorRepo.Validate(token)

	if err != nil {
		return nil, err
	}

	user, err := uc.UserRepo.FindOrCreate(authModel)
	if err != nil {
		return nil, err
	}

	return user, nil
}
