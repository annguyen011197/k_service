package usecases

import (
	"context"

	models "github.com/annguyen011197/http_server/internal/core/domain/entities"
	k_errors "github.com/annguyen011197/http_server/internal/core/domain/entities/errors"
	rp "github.com/annguyen011197/http_server/internal/core/domain/repositories"
	"golang.org/x/crypto/bcrypt"
)

// UserUseCase defines the interface for user-related business logic.
type UserUseCase interface {
	Register(ctx context.Context, email, password, name string) (*models.User, error)
	SignIn(ctx context.Context, email, password string) (string, error)
	ValidateToken(ctx context.Context, tokenString string) (*models.User, error)
}

// userUseCase implements the business logic for user-related operations.
type userUseCase struct {
	userRepo rp.UserRepository
	authRepo rp.AuthenticatorRepository
}

// NewUserUseCase creates a new user use case handler.
func NewUserUseCase(repo rp.UserRepository, authRepo rp.AuthenticatorRepository) UserUseCase {
	return &userUseCase{
		userRepo: repo,
		authRepo: authRepo,
	}
}

// Register creates a new user, hashes their password, and saves them to the repository.
func (uc *userUseCase) Register(ctx context.Context, email, password, name string) (*models.User, error) {
	// Check if a user with the given email already exists.
	if _, err := uc.userRepo.FindByEmail(ctx, email); err == nil {
		return nil, k_errors.ErrUserExists
	}

	// Hash the password for secure storage.
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user, err := uc.userRepo.Create(ctx, email, string(hashedPassword), name)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// SignIn verifies user credentials and returns a JWT token upon success.
func (uc *userUseCase) SignIn(ctx context.Context, email, password string) (string, error) {
	panic("Not implemented")
}

// ValidateToken parses and validates a JWT, returning the associated user.
func (uc *userUseCase) ValidateToken(ctx context.Context, tokenString string) (*models.User, error) {
	authModel, err := uc.authRepo.Validate(ctx, tokenString)
	if err != nil {
		return nil, err
	}
	user, err := uc.userRepo.FindOrCreate(ctx, authModel)
	if err != nil {
		return nil, err
	}
	return user, nil
}
