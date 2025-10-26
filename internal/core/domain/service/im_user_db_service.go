package service

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	models "github.com/annguyen011197/http_server/internal/core/domain/entities"
	k_errors "github.com/annguyen011197/http_server/internal/core/domain/entities/errors"
)

type IMUserDBService struct {
	users             map[string]*models.User
	subscriptionPlans map[string]*models.SubscriptionPlan
	userSubscriptions map[string]*models.UserSubscription
	usersLimit        map[string]*models.UserRateLimit
}

func NewIMUserDBService() *IMUserDBService {
	mapUser, err := LoadFromJSON[*models.User]("./internal/core/data/im/users.json")
	if err != nil {
		fmt.Println("Error loading users from JSON:", err)
	}

	subscriptionPlans, err := LoadFromJSON[*models.SubscriptionPlan]("./internal/core/data/im/subscription_plans.json")
	if err != nil {
		fmt.Println("Error loading subscription plans from JSON:", err)
	}

	userSubscriptions, err := LoadFromJSON[*models.UserSubscription]("./internal/core/data/im/user_subscriptions.json")
	if err != nil {
		fmt.Println("Error loading user subscriptions from JSON:", err)
	}

	usersLimit, err := LoadFromJSON[*models.UserRateLimit]("./internal/core/data/im/users_limit.json")
	if err != nil {
		fmt.Println("Error loading users limits from JSON:", err)
	}

	return &IMUserDBService{
		users:             mapUser,
		subscriptionPlans: subscriptionPlans,
		userSubscriptions: userSubscriptions,
		usersLimit:        usersLimit,
	}
}

func (s *IMUserDBService) GetUserSubscription(userID string) (*models.UserSubscription, error) {
	if userSubscription, exists := s.userSubscriptions[userID]; exists {
		return userSubscription, nil
	}
	return nil, k_errors.ErrNotFound
}

func (s *IMUserDBService) FindOrCreate(auth *models.Authenticated) (*models.User, error) {
	if user, exists := s.users[auth.ID]; exists {
		return user, nil
	}
	newUser := &models.User{
		ID:    auth.ID,
		Name:  auth.Name,
		Email: auth.Email,
	}
	s.users[auth.ID] = newUser
	err := SaveToJSON("./internal/core/data/im/users.json", s.users)
	if err != nil {
		return nil, err
	}
	return newUser, nil
}

func (s *IMUserDBService) GetRateLimit(user models.User, function string) (*models.UserRateLimit, error) {
	key := fmt.Sprintf("%s_%s", function, user.ID)
	if userLimit, exists := s.usersLimit[key]; exists {
		return userLimit, nil
	}
	return &models.UserRateLimit{}, k_errors.ErrNotFound
}

func (s *IMUserDBService) GetRemainingRateLimit(user models.User, function string) (int, error) {
	key := fmt.Sprintf("%s_%s", function, user.ID)
	if userLimit, exists := s.usersLimit[key]; exists {
		return userLimit.Remaining, nil
	}
	return 0, k_errors.ErrNotFound
}

func (s *IMUserDBService) UpdateRateLimit(user models.User, function string, newLimit int) error {
	key := fmt.Sprintf("%s_%s", function, user.ID)
	if userLimit, exists := s.usersLimit[key]; exists {
		userLimit.Remaining = newLimit
		s.usersLimit[key] = userLimit
		err := SaveToJSON("./internal/core/data/im/users_limit.json", s.usersLimit)
		if err != nil {
			return err
		}
		return nil
	}
	return k_errors.ErrNotFound
}

func (s *IMUserDBService) CreateRateLimit(user models.User, function string) error {
	userSubscription, err := s.GetUserSubscription(user.ID)
	if err != nil {
		return err
	}

	subscriptionPlan, err := s.GetSubscriptionPlan(userSubscription.PlanID)
	if err != nil {
		return err
	}

	rateLimit, ok := subscriptionPlan.RateLimits[function]
	if !ok {
		return k_errors.ErrNotFound
	}

	key := fmt.Sprintf("%s_%s", function, user.ID)
	if _, exists := s.usersLimit[key]; exists {
		return k_errors.ErrAlreadyExists
	}
	now := time.Now().UTC().UnixMilli()
	newUserLimit := &models.UserRateLimit{
		UserID:     user.ID,
		Function:   function,
		Remaining:  rateLimit.Limit,
		MaxLimit:   rateLimit.Limit,
		LastUpdate: now,
		ResetTime:  int64(rateLimit.WindowSec) + now,
	}
	s.usersLimit[key] = newUserLimit
	err = SaveToJSON("./internal/core/data/im/users_limit.json", s.usersLimit)
	if err != nil {
		return err
	}
	return nil
}

func (s *IMUserDBService) GetSubscriptionPlan(planID string) (*models.SubscriptionPlan, error) {
	if subscriptionPlan, exists := s.subscriptionPlans[planID]; exists {
		return subscriptionPlan, nil
	}
	return nil, k_errors.ErrNotFound
}

func LoadFromJSON[V any](filePath string) (map[string]V, error) {
	// 1. Read the entire file content
	jsonData, err := os.ReadFile(filePath)
	if err != nil {
		// Return an empty map of the specific type V and the error
		return map[string]V{}, err
	}

	// 2. Declare a variable of the generic map type
	var loadedData map[string]V

	// 3. Unmarshal the JSON data into the generic map
	err = json.Unmarshal(jsonData, &loadedData)
	if err != nil {
		// Return an empty map of the specific type V and the error
		return map[string]V{}, err
	}

	// 4. Return the loaded data
	return loadedData, nil
}

func SaveToJSON[V any](filePath string, data map[string]V) error {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal data to JSON: %w", err)
	}

	err = os.WriteFile(filePath, jsonData, 0644)
	if err != nil {
		return fmt.Errorf("failed to write data to JSON file: %w", err)
	}
	fmt.Println("Users saved to", filePath)
	return nil
}
