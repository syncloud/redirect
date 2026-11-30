package model

type UserEmailResponse struct {
	Email        string  `json:"email"`
	PendingEmail *string `json:"pending_email"`
}
