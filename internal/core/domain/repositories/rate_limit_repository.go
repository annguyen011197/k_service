package repositories

import models "github.com/annguyen011197/http_server/internal/core/domain/entities"

type RateLimitRepository interface {
	CheckRateLimit(user models.User, function string) (bool, error)
	UpdateRateLimit(user models.User, function string, newLimit int) error
	CreateRateLimit(user models.User, function string) error
}
