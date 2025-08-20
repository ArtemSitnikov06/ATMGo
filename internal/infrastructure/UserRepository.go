package infrastructure

import (
	"fullATM/internal/models"
	"gorm.io/gorm"
)

type IUserRepository interface {
	Create(user *models.User) error
	Get(login string) (models.User, error)
	Update(user *models.User) error
	Delete(user *models.User) error

	GetAll() ([]models.User, error)

	DeleteFriend(firstUser *models.User, secondUser *models.User) error

	AddFriend(firstUser, secondUser *models.User) error
}

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (u *UserRepository) Create(user *models.User) error {
	return u.db.Create(user).Error
}

func (u *UserRepository) Get(login string) (models.User, error) {
	var user models.User
	err := u.db.Preload("Friends").Where("login = ?", login).First(&user).Error
	return user, err
}

func (u *UserRepository) Update(user *models.User) error {
	tx := u.db.Begin()
	if err := u.db.Model(&models.User{}).Where("login = ?", user.Login).Updates(map[string]interface{}{
		"login":      user.Login,
		"name":       user.Name,
		"age":        user.Age,
		"gender":     user.Gender,
		"hair_color": user.HairColor,
	}).Error; err != nil {
		tx.Rollback()
		return err
	}

	var dbUser models.User
	if err := u.db.Where("login = ?", user.Login).First(&dbUser).Error; err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Model(&dbUser).Association("Friends").Replace(user.Friends); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error

}

func (u *UserRepository) Delete(user *models.User) error {
	return u.db.Delete(user).Error
}

func (u *UserRepository) GetAll() ([]models.User, error) {
	var users []models.User

	err := u.db.Preload("Friends").Find(&users).Error
	return users, err
}

func (u *UserRepository) DeleteFriend(firstUser *models.User, secondUser *models.User) error {
	tx := u.db.Begin()

	if err := tx.Model(firstUser).Association("Friends").Delete(secondUser); err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Model(secondUser).Association("Friends").Delete(firstUser); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func (u *UserRepository) AddFriend(firstUser, secondUser *models.User) error {
	tx := u.db.Begin()

	if err := tx.Model(firstUser).Association("Friends").Append(secondUser); err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Model(secondUser).Association("Friends").Append(firstUser); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}
