package models

type Authenticated struct {
	Provider string
	Token    string
	ID       string
	Email    string
	Name     string
}
