package repositories

import models "github.com/annguyen011197/http_server/internal/core/domain/entities"

type SubscriptionRepository interface {
	GetSubscription(userID string) (*models.UserSubscription, error)
}
