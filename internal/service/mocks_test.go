package service

import (
	"context"
	"lexinow/internal/dto"
)

type mockDictModule struct {
	definitions []*dto.WordDefinition
	words       []string
	err         error
}

func (m *mockDictModule) GetWordDefinitions(_ context.Context, _ string) ([]*dto.WordDefinition, error) {
	return m.definitions, m.err
}

func (m *mockDictModule) SearchWordsByPrefix(_ context.Context, _ string, _ int) ([]string, error) {
	return m.words, m.err
}

type mockAccountModule struct {
	account *dto.Account
	err     error
}

func (m *mockAccountModule) CreateAccount(_ context.Context, _ *dto.Account) (*dto.Account, error) {
	return m.account, m.err
}

func (m *mockAccountModule) GetAccountByExternalId(_ context.Context, _ string) (*dto.Account, error) {
	return m.account, m.err
}
