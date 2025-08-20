package services

import (
	"fullATM/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"testing"
)

type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(user *models.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *MockUserRepository) Get(login string) (models.User, error) {
	args := m.Called(login)
	return args.Get(0).(models.User), args.Error(1)
}

func (m *MockUserRepository) Update(user *models.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(user *models.User) error {
	args := m.Called(user)
	return args.Error(0)

}

func TestUserService_CreateUser(t *testing.T) {
	mockRepo := new(MockUserRepository)
	userService := NewUserService(mockRepo)
	user := &models.User{
		Login:     "artem",
		Name:      "artem",
		Age:       0,
		Gender:    "Male",
		HairColor: "Blonde",
		Friends:   nil,
	}
	mockRepo.On("Create", user).Return(nil)

	err := userService.CreateUser(user)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}
func TestUserService_GetUser_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	userService := NewUserService(mockRepo)

	expectedUser := models.User{
		Login:  "artem",
		Name:   "Artem",
		Gender: "Male",
	}

	mockRepo.On("Get", "artem").Return(expectedUser, nil)

	user, err := userService.GetUser("artem")

	assert.NoError(t, err)
	assert.Equal(t, expectedUser, user)
	mockRepo.AssertExpectations(t)
}

func TestUserService_UpdateUser(t *testing.T) {
	mockRepo := new(MockUserRepository)
	userService := NewUserService(mockRepo)

	updateUser := &models.User{
		Login:     "1",
		Name:      "2",
		Age:       1,
		Gender:    "Male",
		HairColor: "Blonde",
		Friends:   nil,
	}

	mockRepo.On("Update", updateUser).Return(nil)

	err := userService.UpdateUser(updateUser)
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)

}

func TestUserService_DeleteUser(t *testing.T) {
	mockRepo := new(MockUserRepository)
	userService := NewUserService(mockRepo)

	deleteUser := &models.User{
		Login:     "1",
		Name:      "2",
		Age:       1,
		Gender:    "Male",
		HairColor: "Blonde",
		Friends:   nil,
	}

	mockRepo.On("Delete", deleteUser).Return(nil)

	err := userService.DeleteUser(deleteUser)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)

}
