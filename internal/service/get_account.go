package service

import (
	"context"
)

type GetAccountRequest struct {
	Id string `uri:"id" binding:"required"`
}

type GetAccountResponse struct {
	Id       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

func (h *Handler) GetAccount(ctx context.Context, req *GetAccountRequest) (*GetAccountResponse, error) {
	account, err := h.accountModule.GetAccountByExternalId(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return &GetAccountResponse{
		Id:       account.Id,
		Username: account.Username,
		Email:    account.Email,
	}, nil
}
