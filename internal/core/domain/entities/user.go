package models

type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}


type UserRateLimit struct {
	UserID     string `json:"user_id"`
	Function   string `json:"function"`
	Remaining  int    `json:"remaining"`
	MaxLimit   int    `json:"max_limit"`
	LastUpdate int64  `json:"last_update"`
	ResetTime  int64  `json:"reset_time"`
}
