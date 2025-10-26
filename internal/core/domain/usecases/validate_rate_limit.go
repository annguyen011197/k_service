package usecases

import (
	"errors"

	models "github.com/annguyen011197/http_server/internal/core/domain/entities"
	k_errors "github.com/annguyen011197/http_server/internal/core/domain/entities/errors"
	rp "github.com/annguyen011197/http_server/internal/core/domain/repositories"
)

type ValidateRateLimitUseCase struct {
	RateLimitRepo rp.RateLimitRepository
	UserRepo      rp.UserRepository
}

func NewValidateRateLimitUseCase(rateLimitRepo rp.RateLimitRepository, userRepo rp.UserRepository) ValidateRateLimitUseCase {
	return ValidateRateLimitUseCase{
		RateLimitRepo: rateLimitRepo,
		UserRepo:      userRepo,
	}
}

func (uc *ValidateRateLimitUseCase) Execute(user models.User, function string) (bool, error) {
	// find correct function name base on function and user subscription plan
	// for now, we just use function name directly
	isAllowed, err := uc.RateLimitRepo.CheckRateLimit(user, function)
	if err != nil {
		if errors.Is(err, k_errors.ErrNotFound) {
			// create new rate limit for user
			err = uc.RateLimitRepo.CreateRateLimit(user, function)
			if err != nil {
				return false, err
			}
			return uc.Execute(user, function)
		} else if errors.Is(err, k_errors.ErrRateLimited) {
			return false, nil
		} else {
			return false, err
		}
	}
	return isAllowed, nil
}
