package dm

import (
	"context"
	"lexinow/internal/dataaccess/db"
	"lexinow/internal/dataaccess/db/models"
	"lexinow/internal/utils/idutil"
)

type Account struct {
	db *db.Account
}

func NewAccount(db *db.Account) *Account {
	return &Account{
		db: db,
	}
}

// Create generates and populates account.ExternalId before inserting into DB
// account.ExternalId will be overwritten if it is already provided.
func (a Account) Create(ctx context.Context, account *models.Account) error {
	account.ExternalId = idutil.GenerateUUID()
	result := a.db.WithContext(ctx).Create(account)
	return result.Error
}

func (a Account) GetByExternalId(ctx context.Context, externalId string) (*models.Account, error) {
	account := &models.Account{ExternalId: externalId}
	result := a.db.WithContext(ctx).First(account)
	if err := result.Error; err != nil {
		return nil, err
	}

	return account, nil
}
