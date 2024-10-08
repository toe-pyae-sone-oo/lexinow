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

// Create generates and populates account.UUID before inserting into DB
// account.UUID will be overwritten if it is already provided.
func (a Account) Create(ctx context.Context, account *models.Account) error {
	account.UUID = idutil.GenerateUUID()
	result := a.db.WithContext(ctx).Create(account)
	return result.Error
}
