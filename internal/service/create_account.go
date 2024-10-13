package service

import (
	"context"
	"lexinow/internal/dto"
	"lexinow/internal/errz"
	val "lexinow/internal/service/validation"
)

type CreateAccountRequest struct {
	Username string `form:"username"`
	Email    string `form:"email"`
}

func (r *CreateAccountRequest) Validate() error {
	var (
		usernameErr *errz.Error
		emailErr    *errz.Error
	)

	if err := val.And(val.RequiredString(r.Username), val.StringLength(r.Username, usernameMinLength, usernameMaxLength)).Validate(); err != nil {
		usernameErr = errz.New(errz.PARAM, "username is invalid").WithField("username", err.Error())
	}

	if err := val.And(val.RequiredString(r.Email), val.Email(r.Email)).Validate(); err != nil {
		emailErr = errz.New(errz.PARAM, "email is invalid").WithField("email", err.Error())
	}

	return errz.Merge(usernameErr, emailErr)
}

type CreateAccountResponse struct {
	Id       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

func (h *Handler) CreateAccount(ctx context.Context, req *CreateAccountRequest) (*CreateAccountResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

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
