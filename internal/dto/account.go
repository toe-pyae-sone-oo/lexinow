package dto

import "lexinow/internal/dataaccess/db/models"

type Account struct {
	Id       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

func NewAccountFromModel(model *models.Account) *Account {
	return &Account{
		Id:       model.ExternalId,
		Username: model.Username,
		Email:    model.Email,
	}
}
