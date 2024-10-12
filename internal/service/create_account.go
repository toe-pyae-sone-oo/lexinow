package service

import (
	"context"
	"lexinow/internal/dto"
)

type CreateAccountRequest struct {
	Username string `form:"username" binding:"required,min=6"`
	Email    string `form:"email" binding:"required,email"`
}

type CreateAccountResponse struct {
	Id       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

func (h *Handler) CreateAccount(ctx context.Context, req *CreateAccountRequest) (*CreateAccountResponse, error) {
	createdAccount, err := h.accountModule.CreateAccount(ctx, &dto.Account{
		Username: req.Username,
		Email:    req.Email,
	})
	if err != nil {
		return nil, err
	}

	return &CreateAccountResponse{
		Id:       createdAccount.Id,
		Username: createdAccount.Username,
		Email:    createdAccount.Email,
	}, nil
}
