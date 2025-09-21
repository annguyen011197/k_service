package core

import (
	"firebase.google.com/go/auth"
	app_firebase "github.com/annguyen011197/http_server/internal/core/data/firebase"
	"github.com/annguyen011197/http_server/internal/core/data/im"
	"github.com/annguyen011197/http_server/internal/core/domain/repositories"
	"github.com/annguyen011197/http_server/internal/core/domain/usecases"
	"github.com/annguyen011197/http_server/internal/core/presentation/http"
)

type Container struct {
	firebaseAuthenticatorRepo repositories.AuthenticatorRepository
	userRepo                  repositories.UserRepository

	aiRepo repositories.AIRepository
}

func NewContainer(
	authClient *auth.Client,
) *Container {
	firebaseAuthenticatorRepo := app_firebase.NewFirebaseAuthenticator(authClient)
	userRepo := im.NewIMUserRepository()
	aiRepo := im.NewMockAIRepository()
	return &Container{
		firebaseAuthenticatorRepo: firebaseAuthenticatorRepo,
		userRepo:                  userRepo,
		aiRepo:                    aiRepo,
	}
}

func (c *Container) GetFirebaseAuthenticatorRepo() repositories.AuthenticatorRepository {
	return c.firebaseAuthenticatorRepo
}

func (c *Container) GetUserRepo() repositories.UserRepository {
	return c.userRepo
}

func (c *Container) GetAIRepo() repositories.AIRepository {
	return c.aiRepo
}

func (c *Container) NewValidateUserUseCase() *usecases.ValidateUserUseCase {
	return &usecases.ValidateUserUseCase{
		AuthenticatorRepo: c.firebaseAuthenticatorRepo,
		UserRepo:          c.userRepo,
	}
}

func (c *Container) NewUserHandler() *http.UserHandler {
	return http.NewUserHandler(
		*c.NewValidateUserUseCase(),
	)
}

func (c *Container) NewTextToImageHandler() *http.TextToImageHandler {
	return http.NewTextToImageHandler(
		c.aiRepo,
	)
}
