package infrastructure

import (
	"fullATM/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IAccountRepository interface {
	Create(account *models.Account) error

	Get(uuid uuid.UUID) (models.Account, error)

	UpdateBalance(accountID uuid.UUID, newBalance float64) error

	Delete(account *models.Account) error

	GetAll() ([]models.Account, error)

	WithTx(tx *gorm.DB) *AccountRepository
}

type AccountRepository struct {
	db *gorm.DB
}

func NewAccountRepository(db *gorm.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

func (a *AccountRepository) Create(account *models.Account) error {
	return a.db.Create(account).Error
}

func (a *AccountRepository) WithTx(tx *gorm.DB) *AccountRepository {
	return &AccountRepository{db: tx}
}

func (a *AccountRepository) Get(uuid uuid.UUID) (models.Account, error) {
	var acc models.Account

	err := a.db.Where("ID = ?", uuid).First(&acc).Error

	return acc, err
}

func (a *AccountRepository) UpdateBalance(accountID uuid.UUID, newBalance float64) error {
	return a.db.Model(&models.Account{}).
		Where("id = ?", accountID).
		Update("balance", newBalance).
		Error
}

func (a *AccountRepository) Delete(account *models.Account) error {
	return a.db.Delete(account).Error
}

func (a *AccountRepository) GetAll() ([]models.Account, error) {
	var accounts []models.Account
	err := a.db.Preload("User").Preload("HistoryTransaction").Find(&accounts).Error
	return accounts, err
}
