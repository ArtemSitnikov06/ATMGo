package services

import (
	"fullATM/internal/infrastructure"
	"fullATM/internal/models"
	"fullATM/internal/services/dtos"
	"github.com/google/uuid"
)

type ITransactionService interface {
	GetAllFiltered(id uuid.UUID, transaction models.Operation) ([]dtos.TransactionDTO, error)
}

type TransactionService struct {
	TrnRepo infrastructure.ITransactionRepository
}

func NewTransactionService(trnRepo infrastructure.ITransactionRepository) *TransactionService {
	return &TransactionService{TrnRepo: trnRepo}
}

func (t *TransactionService) GetAllFiltered(id uuid.UUID, transaction models.Operation) ([]dtos.TransactionDTO, error) {
	var operations []dtos.TransactionDTO

	transactions, err := t.TrnRepo.GetAll()
	if err != nil {
		return nil, err
	}

	for _, trn := range transactions {

		if id != uuid.Nil && trn.AccountID != id {
			continue
		}

		if transaction != "" && trn.TypeOperation != transaction {
			continue
		}

		operations = append(operations, dtos.TransactionDTO{
			Id:        trn.ID,
			Amount:    trn.Amount,
			AccountId: trn.AccountID,
			Operation: string(trn.TypeOperation),
		})
	}
	return operations, nil

}
