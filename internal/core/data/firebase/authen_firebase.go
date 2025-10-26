package app_firebase

import (
	"context"
	"log/slog"

	"firebase.google.com/go/auth"
	models "github.com/annguyen011197/http_server/internal/core/domain/entities"
	"github.com/annguyen011197/http_server/internal/core/domain/repositories"
)

type FirebaseAuthenticator struct {
	client *auth.Client
}

func NewFirebaseAuthenticator(client *auth.Client) repositories.AuthenticatorRepository {
	return &FirebaseAuthenticator{client: client}
}

// Validate implements interfaces.AuthenticatorValidation.
func (f *FirebaseAuthenticator) Validate(ctx context.Context, token string) (*models.Authenticated, error) {
	authToken, err := f.client.VerifyIDToken(ctx, token)
	if err != nil {
		return nil, err
	}
	slog.Debug("Verified ID token", "uid", authToken.UID, "claims", authToken.Claims)
	return &models.Authenticated{
		Provider: "firebase",
		Token:    token,
		ID:       authToken.UID,
		Name:     getStringClaim(authToken.Claims, "name"),
		Email:    getStringClaim(authToken.Claims, "email"),
	}, nil
}

func getStringClaim(claims map[string]interface{}, key string) string {
	if val, ok := claims[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}
