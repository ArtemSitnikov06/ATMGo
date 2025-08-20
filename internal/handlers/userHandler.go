package handlers

import (
	"errors"
	"fullATM/internal/handlers/dtos"
	"fullATM/internal/models"
	"fullATM/internal/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
	"strings"
)

type UserHandler struct {
	serviceUser services.IUserService
}

func NewUserHandler(serviceUser services.IUserService) *UserHandler {
	return &UserHandler{serviceUser: serviceUser}
}

func (h *UserHandler) RegisterRoutes(r *gin.Engine) {
	users := r.Group("/users")
	{
		users.POST("/", h.CreateUser)
		users.GET("/:login", h.GetUser)
		users.GET("/", h.GetAllUsers)
		users.DELETE("/:login", h.DeleteUser)
		users.POST("/friends", h.AddFriends)
		users.DELETE("/friends", h.DeleteFriends)
		users.GET("/friends/:login", h.GetFriendsByLogin)
	}
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var userDto dtos.UserCreateDTO

	err := c.ShouldBindJSON(&userDto)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"})
		return
	}

	user := &models.User{
		Login:     userDto.Login,
		Name:      userDto.Name,
		Age:       userDto.Age,
		Gender:    userDto.Gender,
		HairColor: userDto.HairColor,
		Friends:   nil,
	}

	if err := h.serviceUser.CreateUser(user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(201, user)

}

func (h *UserHandler) GetUser(c *gin.Context) {
	login := c.Param("login")

	user, err := h.serviceUser.GetUser(login)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	response := dtos.UserResponse{
		Login:     user.Login,
		Gender:    string(user.Gender),
		HairColor: string(user.HairColor),
	}
	c.JSON(200, response)
}

func (h *UserHandler) GetAllUsers(c *gin.Context) {

	hairColor := c.Query("hair_color")
	gender := c.Query("gender")

	users, err := h.serviceUser.GetFilteredUsers(models.Gender(gender), models.HairColor(hairColor))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, users)
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	login := c.Param("login")

	if err1 := h.serviceUser.DeleteUser(login); err1 != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err1.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "user deleted successfully"})
}

func (h *UserHandler) AddFriends(c *gin.Context) {
	var friends dtos.Friends

	if err := c.ShouldBindJSON(&friends); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"})
		return
	}

	err := h.serviceUser.AddFriend(friends.FirstLogin, friends.SecondLogin)
	if err != nil {
		if strings.Contains(err.Error(), "already friends") {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		}
		if strings.Contains(err.Error(), "failed") {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.JSON(200, gin.H{"message": "friends added successfully"})

}

func (h *UserHandler) DeleteFriends(c *gin.Context) {
	var friends dtos.Friends

	if err := c.ShouldBindJSON(&friends); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"})
	}

	err := h.serviceUser.DeleteFriend(friends.FirstLogin, friends.SecondLogin)
	if err != nil {
		if strings.Contains(err.Error(), "are not friends") {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		}
		if strings.Contains(err.Error(), "failed") {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.JSON(200, gin.H{"message": "friends deleted successfully"})
}

func (h *UserHandler) GetFriendsByLogin(c *gin.Context) {

	login := c.Param("login")

	friends, err := h.serviceUser.GetFriendsByLogin(login)
	if err != nil {
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			c.JSON(404, gin.H{"error": err.Error()})
		default:
			c.JSON(500, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(200, friends)
}
