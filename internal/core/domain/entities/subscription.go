package models

import "time"

type SubscriptionPlan struct {
	ID         string              `json:"id"`
	Name       string              `json:"name"`
	RateLimits map[string]RateLimit `json:"rate_limits"` // Keyed by function name
}

type RateLimit struct {
	Limit     int `json:"limit"`
	WindowSec int `json:"window_sec"`
}

type UserSubscription struct {
	UserID    string    `json:"user_id"`
	PlanID    string    `json:"plan_id"`
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}