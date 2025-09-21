package im

import (
	"fmt"

	"github.com/annguyen011197/http_server/internal/core/domain/repositories"
)

type MockAIRepository struct{}

func NewMockAIRepository() repositories.AIRepository {
	return &MockAIRepository{}
}

func (r *MockAIRepository) TextToImage(text string, width int, height int, style string) (string, error) {
	url := fmt.Sprintf("https://picsum.photos/%d/%d", width, height)
	return url, nil
}
