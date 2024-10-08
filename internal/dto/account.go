package dto

import "lexinow/internal/dataaccess/db/models"

type Account struct {
	Username string `json:"username"`
	Email    string `json:"email"`
}

type CreatedAccountInfo struct {
	Id       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

func NewCreatedAccountInfoFromModel(model *models.Account) *CreatedAccountInfo {
	return &CreatedAccountInfo{
		Id:       model.UUID,
		Username: model.Username,
		Email:    model.Email,
	}
}
