package infrastructure

import (
	"fullATM/internal/models"
	"gorm.io/gorm"
)

type ITransactionRepository interface {
	Create(transaction *models.Transaction) error

	WithTx(tx *gorm.DB) *TransactionRepository

	GetAll() ([]models.Transaction, error)
}

type TransactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (t *TransactionRepository) WithTx(tx *gorm.DB) *TransactionRepository {
	return &TransactionRepository{db: tx}
}

func (t *TransactionRepository) Create(transaction *models.Transaction) error {
	return t.db.Create(transaction).Error
}

func (t *TransactionRepository) GetAll() ([]models.Transaction, error) {
	var transactions []models.Transaction

	if err := t.db.Preload("Account").Find(&transactions).Error; err != nil {
		return nil, err
	}

	return transactions, nil
}
