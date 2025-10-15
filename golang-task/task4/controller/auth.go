package controller

import (
	"golang-task/task4/config"
	"golang-task/task4/model"
	"golang-task/task4/utils"

	"github.com/gin-gonic/gin"
)

type AuthController struct{}

type RegistryRequest struct {
	Username string `json:"username" binding:"required,min=3,max=30"`
	Password string `json:"password" binding:"required,min=6"`
	Email    string `json:"email" binding:"required,email"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type AuthResponse struct {
	Token string     `json:"token"`
	User  model.User `json:"user"`
}

func (ac *AuthController) Registry(c *gin.Context) {
	var regReq RegistryRequest
	if err := c.ShouldBindJSON(&regReq); err != nil {
		utils.BadRequest(c, err.Error())
	}

	var existUser model.User
	if err := config.GetDB().Where("username = ?", regReq.Username).First(&existUser).Error; err == nil {
		utils.BadRequest(c, "username already exist!")
	}
	if err := config.GetDB().Where("email = ?", regReq.Email).First(&existUser).Error; err == nil {
		utils.BadRequest(c, "email already exist!")
	}

	user := model.User{
		Username: regReq.Username,
		Email:    regReq.Email,
		Password: regReq.Password,
	}

	if err := config.GetDB().Create(&user).Error; err != nil {
		utils.InternalServerError(c, "failed to create user!")
		return
	}
	token, err := utils.GenerateToken(user.ID, user.Username)
	if err != nil {
		utils.InternalServerError(c, "failed to generate token!")
		return
	}
	utils.Success(c, AuthResponse{
		Token: token,
		User:  user,
	})

}

func (ac *AuthController) Login(c *gin.Context) {
	var logReq LoginRequest
	if err := c.ShouldBindJSON(&logReq); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	var user model.User
	if err := config.GetDB().Where("username = ?", logReq.Username).First(&user); err != nil {
		utils.Unauthorized(c, "invalid username or password ")
		return
	}

	if !user.CheckPassword(logReq.Password) {
		utils.Unauthorized(c, "invalid username or password ")
		return
	}

	token, err := utils.GenerateToken(user.ID, user.Username)
	if err != nil {
		utils.InternalServerError(c, "failed to generate token")
	}
	utils.Success(c, AuthResponse{
		Token: token,
		User:  user,
	})

}

func (ac *AuthController) GetProfile(c *gin.Context) {
	userId, exists := c.Get("userId")
	if !exists {
		utils.Unauthorized(c, "user not authenticated")
		return
	}
	var user model.User
	if err := config.GetDB().First(&user, userId).Error; err != nil {
		utils.InternalServerError(c, "user not found")
		return
	}
	utils.Success(c, user)
}
