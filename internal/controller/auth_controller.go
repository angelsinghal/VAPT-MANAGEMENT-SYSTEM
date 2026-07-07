package controller

import (
	"net/http"
	"strconv"
	"time"

	"github.com/angel/vapt-management-system/internal/dto"
	"github.com/angel/vapt-management-system/internal/service"
	"github.com/gin-gonic/gin"
)

type AuthController struct {
	authService *service.AuthService
}

func NewAuthController(authService *service.AuthService) *AuthController {
	return &AuthController{authService: authService}
}

func (c *AuthController) Login(ctx *gin.Context) {
	var req dto.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.APIResponse{Success: false, Message: "validation failed", Error: err.Error()})
		return
	}

	token, user, err := c.authService.Login(req.Email, req.Password, ctx.ClientIP())
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, dto.APIResponse{Success: false, Message: "invalid credentials", Error: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, dto.APIResponse{Success: true, Message: "login successful", Data: dto.LoginResponse{AccessToken: token, TokenType: "Bearer", ExpiresIn: int((24 * time.Hour).Minutes()), User: user}})
}

func (c *AuthController) ChangePassword(ctx *gin.Context) {
	user_id := ctx.Value("user_id")
	userID, _ := strconv.Atoi(user_id.(string))

	var req dto.ChangePasswordRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.APIResponse{Success: false, Message: "validation failed", Error: err.Error()})
		return
	}

	err := c.authService.ChangePassword(uint(userID), req.OldPassword, req.NewPassword, ctx.ClientIP())
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, dto.APIResponse{Success: false, Message: "invalid credentials", Error: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, dto.APIResponse{Success: true, Message: "password changed successfully", Data: nil})
}