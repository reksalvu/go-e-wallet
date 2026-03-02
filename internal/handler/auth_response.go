package handler

import "github.com/google/uuid"

type AuthRegisterResponse struct {
	UserID uuid.UUID `json:"user_id"`
	Email  string    `json:"email"`
}

type AuthLoginResponse struct {
	AccessToken string `json:"access_token"`
}

type AuthGetProfileReposnse struct {
	UserID uuid.UUID `json:"user_id"`
	Name   string    `json:"name"`
	Email  string    `json:"email"`
}
