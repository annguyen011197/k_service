package im

import (
	"encoding/json"
	"fmt"
	"os"

	models "github.com/annguyen011197/http_server/internal/core/domain/entities"
	"github.com/annguyen011197/http_server/internal/core/domain/repositories"
)

type IMUserRepository struct {
	users map[string]*models.User
}

func NewIMUserRepository() repositories.UserRepository {
	mapUser, err := LoadFromJSON("./internal/core/data/im/users.json")
	if err != nil {
		fmt.Println("Error loading users from JSON:", err)
	}
	return &IMUserRepository{
		users: mapUser,
	}
}

func (r *IMUserRepository) FindOrCreate(auth *models.Authenticated) (*models.User, error) {
	if user, exists := r.users[auth.ID]; exists {
		return user, nil
	}
	newUser := &models.User{
		ID:    auth.ID,
		Name:  auth.Name,
		Email: auth.Email,
	}
	r.users[auth.ID] = newUser
	err := SaveToJSON("./internal/core/data/im/users.json", r.users)
	if err != nil {
		return nil, err
	}
	return newUser, nil
}

func LoadFromJSON(filePath string) (map[string]*models.User, error) {
	jsonData, err := os.ReadFile(filePath)
	if err != nil {
		return map[string]*models.User{}, err
	}
	var loadedUsers map[string]*models.User
	err = json.Unmarshal(jsonData, &loadedUsers)
	if err != nil {
		return map[string]*models.User{}, err
	}
	return loadedUsers, nil
}

func SaveToJSON(filePath string, users map[string]*models.User) error {
	jsonData, err := json.MarshalIndent(users, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal users to JSON: %w", err)
	}

	err = os.WriteFile(filePath, jsonData, 0644)
	if err != nil {
		return fmt.Errorf("failed to write users to JSON file: %w", err)
	}
	fmt.Println("Users saved to", filePath)
	return nil
}
