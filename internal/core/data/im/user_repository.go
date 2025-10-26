package im

import (
	"context"

	models "github.com/annguyen011197/http_server/internal/core/domain/entities"
	"github.com/annguyen011197/http_server/internal/core/domain/repositories"
	"github.com/annguyen011197/http_server/internal/core/domain/service"
)

type IMUserRepository struct {
	service service.IMUserDBService
}

func NewIMUserRepository() repositories.UserRepository {
	return &IMUserRepository{
		service: service.IMUserDBService{},
	}
}

func NewIMRateLimitRepository() repositories.RateLimitRepository {
	return &IMUserRepository{
		service: service.IMUserDBService{},
	}
}

func NewIMSubscriptionRepository() repositories.SubscriptionRepository {
	return &IMUserRepository{
		service: service.IMUserDBService{},
	}
}

func (r *IMUserRepository) FindOrCreate(ctx context.Context, auth *models.Authenticated) (*models.User, error) {
	return r.service.FindOrCreate(auth)
}

func (r *IMUserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	panic("Not implemented")
}

func (r *IMUserRepository) Create(ctx context.Context, email string, password string, name string) (*models.User, error) {
	panic("Not implemented")
}

// CheckRateLimit implements repositories.RateLimitRepository.
func (r *IMUserRepository) CheckRateLimit(user models.User, function string) (bool, error) {
	userLimit, error := r.service.GetRateLimit(user, function)
	if error != nil {
		return false, error
	}
	return userLimit.Remaining > 0, nil
}

func (r *IMUserRepository) UpdateRateLimit(user models.User, function string, newLimit int) error {
	return r.service.UpdateRateLimit(user, function, newLimit)
}

func (r *IMUserRepository) CreateRateLimit(user models.User, function string) error {
	return r.service.CreateRateLimit(user, function)
}

// GetSubscription implements repositories.SubscriptionRepository.
func (r *IMUserRepository) GetSubscription(userID string) (*models.UserSubscription, error) {
	return r.service.GetUserSubscription(userID)
}
