package model

type UserPasswordChangeRequest struct {
	CurrentPassword *string `json:"current_password"`
	Password        *string `json:"password"`
}
