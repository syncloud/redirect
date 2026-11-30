package model

type UserEmailConfirmRequest struct {
	Token *string `json:"token"`
}
