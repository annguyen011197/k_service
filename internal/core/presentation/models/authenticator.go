package presentation_models

type RegisterRequest struct {
	Name     string `json:"name" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type SignInRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type SignInResponse struct {
	Token string `json:"token"`
}

type SignInWithAppleRequest struct {
	AppleToken string `json:"apple_token" validate:"required"`
}

type SignInWithGoogleRequest struct {
	GoogleToken string `json:"google_token" validate:"required"`
}