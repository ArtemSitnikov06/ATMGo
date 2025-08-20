package services

import (
	"errors"
	"fmt"
	"fullATM/internal/infrastructure"
	"fullATM/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IAccountService interface {
	CreateAccount(userLogin string) (*models.Account, error)

	GetAccount(uuid uuid.UUID) (models.Account, error)

	GetBalance(uuid uuid.UUID) (float64, error)

	Withdraw(amount float64, uuid uuid.UUID) error

	Deposit(amount float64, uuid uuid.UUID) error

	Transfer(fistAccount uuid.UUID, secondAccount uuid.UUID, amount float64) error

	GetAccountsByLogin(login string) ([]uuid.UUID, error)

	GetAllAccounts() ([]uuid.UUID, error)
}

type AccountService struct {
	db       *gorm.DB
	accRepo  infrastructure.IAccountRepository
	userRepo infrastructure.IUserRepository
	trnRepo  infrastructure.ITransactionRepository
}

func NewAccountService(accRepo infrastructure.IAccountRepository, userRepo infrastructure.IUserRepository, trnRepo infrastructure.ITransactionRepository, db *gorm.DB) *AccountService {
	return &AccountService{accRepo: accRepo, userRepo: userRepo, trnRepo: trnRepo, db: db}
}

func (a *AccountService) CreateAccount(userLogin string) (*models.Account, error) {
	user, err := a.userRepo.Get(userLogin)
	if err != nil {
		return nil, err
	}
	account := &models.Account{
		ID:                 uuid.New(),
		UserLogin:          userLogin,
		Balance:            0,
		User:               user,
		HistoryTransaction: nil,
	}

	err1 := a.accRepo.Create(account)
	if err1 != nil {
		return nil, fmt.Errorf("failed to create account: %w", err)
	}

	return account, nil
}

func (a *AccountService) GetAccount(uuid uuid.UUID) (models.Account, error) {
	acc, err := a.accRepo.Get(uuid)
	return acc, err
}

func (a *AccountService) GetBalance(uuid uuid.UUID) (float64, error) {
	acc, err := a.accRepo.Get(uuid)
	if err != nil {
		return 0, err
	}
	return acc.Balance, nil
}

func (a *AccountService) GetAccountsByLogin(login string) ([]uuid.UUID, error) {
	accounts, err := a.accRepo.GetAll()
	if err != nil {
		return nil, err
	}
	var accFinish []uuid.UUID
	for _, v := range accounts {
		if v.UserLogin == login {
			accFinish = append(accFinish, v.ID)
		}
	}
	return accFinish, nil
}

func (a *AccountService) GetAllAccounts() ([]uuid.UUID, error) {
	accounts, err := a.accRepo.GetAll()
	if err != nil {
		return nil, err
	}
	var accFinish []uuid.UUID
	for _, v := range accounts {
		accFinish = append(accFinish, v.ID)
	}
	return accFinish, nil
}

func (a *AccountService) Withdraw(amount float64, id uuid.UUID) error {

	return a.db.Transaction(func(tx *gorm.DB) error {
		accRepo := a.accRepo.WithTx(tx)
		trnRepo := a.trnRepo.WithTx(tx)

		acc, err := accRepo.Get(id)
		if err != nil {
			return err
		}

		if acc.Balance < amount {
			return fmt.Errorf("not enough money to withdraw")
		}

		if err1 := accRepo.UpdateBalance(acc.ID, acc.Balance-amount); err1 != nil {
			return fmt.Errorf("failed to update account: %w", err1)
		}

		transaction := &models.Transaction{
			ID:            uuid.New(),
			AccountID:     acc.ID,
			Account:       acc,
			Amount:        amount,
			TypeOperation: models.Withdraw,
		}

		if err2 := trnRepo.Create(transaction); err2 != nil {
			return err2
		}
		return nil

	})

}

func (a *AccountService) Deposit(amount float64, id uuid.UUID) error {
	return a.db.Transaction(func(tx *gorm.DB) error {
		accRepo := a.accRepo.WithTx(tx)
		trnRepo := a.trnRepo.WithTx(tx)

		acc, err := accRepo.Get(id)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			return fmt.Errorf("failed to get account: %w", err)
		}

		if amount <= 0 {
			return fmt.Errorf("amount must be > 0")
		}

		if err1 := accRepo.UpdateBalance(acc.ID, acc.Balance+amount); err1 != nil {
			return fmt.Errorf("failed to update account: %w", err1)
		}

		transaction := &models.Transaction{
			ID:            uuid.New(),
			AccountID:     acc.ID,
			Account:       acc,
			Amount:        amount,
			TypeOperation: models.Deposit,
		}

		if err2 := trnRepo.Create(transaction); err2 != nil {
			return err2
		}

		return nil

	})

}

func (a *AccountService) Transfer(fistAccount uuid.UUID, secondAccount uuid.UUID, amount float64) error {

	return a.db.Transaction(func(tx *gorm.DB) error {

		if amount <= 0 {
			return fmt.Errorf("amount must be > 0")
		}
		accRepo := a.accRepo.WithTx(tx)
		trnRepo := a.trnRepo.WithTx(tx)

		firstAcc, err := accRepo.Get(fistAccount)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("first account doesn't exist")
		}
		if err != nil {
			return err
		}

		secondAcc, err := accRepo.Get(secondAccount)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("second account doesn't exist")
		}
		if err != nil {
			return err
		}

		firstOwner := firstAcc.UserLogin
		secondOwner := secondAcc.UserLogin

		firstUser, err2 := a.userRepo.Get(firstOwner)
		secondUser, err3 := a.userRepo.Get(secondOwner)

		if err2 != nil || err3 != nil {
			return fmt.Errorf("Failed to get one of user")
		}

		finishAmount := calculate(firstUser, secondUser, amount)

		if amount > firstAcc.Balance {
			return fmt.Errorf("not enough money on first account to tranfer")
		}

		if err4 := accRepo.UpdateBalance(fistAccount, firstAcc.Balance-amount); err4 != nil {
			return fmt.Errorf("failed to update account: %w", err4)
		}

		transaction1 := &models.Transaction{
			ID:            uuid.New(),
			AccountID:     fistAccount,
			Account:       firstAcc,
			Amount:        amount,
			TypeOperation: models.Withdraw,
		}

		if err6 := trnRepo.Create(transaction1); err6 != nil {
			return err6
		}
		if err5 := accRepo.UpdateBalance(secondAccount, secondAcc.Balance+finishAmount); err5 != nil {
			return fmt.Errorf("failed to update account: %w", err5)
		}

		transaction2 := &models.Transaction{
			ID:            uuid.New(),
			AccountID:     secondAccount,
			Account:       secondAcc,
			Amount:        finishAmount,
			TypeOperation: models.Deposit,
		}

		if err7 := trnRepo.Create(transaction2); err7 != nil {
			return err7
		}

		return nil

	})

}

func calculate(firstUser, secondUser models.User, amount float64) float64 {
	if firstUser.Login == secondUser.Login {
		return amount
	} else if containsUser(firstUser.Friends, secondUser.Login) {
		return amount * 0.97
	} else {
		return amount * 0.9
	}
}
