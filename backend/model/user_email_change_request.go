package model

type UserEmailChangeRequest struct {
	CurrentPassword *string `json:"current_password"`
	Email           *string `json:"email"`
}
