package services

import (
	"errors"
	"fmt"
	"fullATM/internal/infrastructure"
	"fullATM/internal/models"
	"gorm.io/gorm"
)

type IUserService interface {
	CreateUser(user *models.User) error
	GetUser(login string) (models.User, error)

	GetAllUsers() ([]models.User, error)

	UpdateUser(user *models.User) error

	DeleteUser(login string) error

	AddFriend(firstLogin string, secondLogin string) error

	DeleteFriend(firstLogin string, secondLogin string) error

	GetFriendsByLogin(login string) ([]string, error)

	GetFilteredUsers(gender models.Gender, hairColor models.HairColor) ([]string, error)
}

type UserService struct {
	userRepo infrastructure.IUserRepository
}

func NewUserService(userRepo infrastructure.IUserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

func (u *UserService) CreateUser(user *models.User) error {
	return u.userRepo.Create(user)
}

func (u *UserService) GetUser(login string) (models.User, error) {
	user, err := u.userRepo.Get(login)
	return user, err
}

func (u *UserService) UpdateUser(user *models.User) error {
	return u.userRepo.Update(user)
}

func (u *UserService) DeleteUser(login string) error {
	user, err := u.userRepo.Get(login)
	if err != nil {
		return err
	}
	return u.userRepo.Delete(&user)
}

func (u *UserService) GetAllUsers() ([]models.User, error) {

	users, err := u.userRepo.GetAll()
	return users, err
}

func (u *UserService) GetFilteredUsers(gender models.Gender, hairColor models.HairColor) ([]string, error) {

	users, err := u.userRepo.GetAll()
	var logins []string
	if err != nil {
		return nil, err
	}

	for _, user := range users {
		if gender != "" && user.Gender != gender {
			continue
		}
		if hairColor != "" && user.HairColor != hairColor {
			continue
		}
		logins = append(logins, user.Login)
	}
	return logins, nil

}

func (u *UserService) AddFriend(firstLogin string, secondLogin string) error {

	firstUser, err := u.userRepo.Get(firstLogin)
	if err != nil {
		return err
	}

	secondUser, err1 := u.userRepo.Get(secondLogin)
	if err1 != nil {
		return err1
	}
	if containsUser(firstUser.Friends, secondUser.Login) || containsUser(secondUser.Friends, firstUser.Login) {
		return fmt.Errorf("users already friends")
	}
	if err2 := u.userRepo.AddFriend(&firstUser, &secondUser); err2 != nil {
		return fmt.Errorf("failed to add friend: %w", err2)
	}

	return nil

}

func (u *UserService) DeleteFriend(firstLogin string, secondLogin string) error {

	firstUser, err := u.userRepo.Get(firstLogin)
	if err != nil {
		return err
	}

	secondUser, err1 := u.userRepo.Get(secondLogin)
	if err1 != nil {
		return err1
	}

	if !containsUser(firstUser.Friends, secondUser.Login) || !containsUser(secondUser.Friends, firstUser.Login) {
		return fmt.Errorf("users are not friends")
	}
	if err2 := u.userRepo.DeleteFriend(&firstUser, &secondUser); err2 != nil {
		return fmt.Errorf("failed to delete friend: %w", err2)
	}
	return nil
}

func (u *UserService) GetFriendsByLogin(login string) ([]string, error) {
	user, err := u.userRepo.Get(login)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("user with login %s doesnt exist: %w", login, err)
	}
	if err != nil {
		return nil, err
	}

	var friends []string
	for _, v := range user.Friends {
		friends = append(friends, v.Login)
	}

	return friends, nil
}

func containsUser(users []*models.User, login string) bool {
	for _, u := range users {
		if u.Login == login {
			return true
		}
	}
	return false
}
