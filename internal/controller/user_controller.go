package controller

import (
	"net/http"
	"strconv"

	"github.com/angel/vapt-management-system/internal/dto"
	"github.com/angel/vapt-management-system/internal/model"
	"github.com/angel/vapt-management-system/internal/service"
	"github.com/gin-gonic/gin"
)

type UserController struct {
	userService *service.UserService
}

func NewUserController(userService *service.UserService) *UserController {
	return &UserController{userService: userService}
}

func (c *UserController) CreateUser(ctx *gin.Context) {
	var req dto.CreateUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.APIResponse{Success: false, Message: "validation failed", Error: err.Error()})
		return
	}
	user := &model.User{Name: req.Name, Email: req.Email, Role: req.Role}
	userID, _ := ctx.Get("user_id")
	var uid uint
	if userID != nil {
		uid = userID.(uint)
	}
	if _, err := c.userService.Create(&uid, "", ctx.ClientIP(), user); err != nil {
		ctx.JSON(http.StatusConflict, dto.APIResponse{Success: false, Message: "user creation failed", Error: err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, dto.APIResponse{Success: true, Message: "user created successfully", Data: gin.H{"user": user}})
}

func (c *UserController) ListUsers(ctx *gin.Context) {
	roleName := ctx.Query("role")
	status := ctx.Query("status")
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	sortBy := ctx.DefaultQuery("sort_by", "created_at")
	order := ctx.DefaultQuery("order", "desc")

	users, total, err := c.userService.List(roleName, status, page, limit, sortBy, order)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.APIResponse{Success: false, Message: "failed to list users", Error: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, dto.APIResponse{Success: true, Message: "users retrieved", Data: gin.H{"users": users, "total": total}})
}

func (c *UserController) UpdateUser(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))
	var req dto.UpdateUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.APIResponse{Success: false, Message: "validation failed", Error: err.Error()})
		return
	}
	userID, _ := ctx.Get("user_id")
	var uid uint
	if userID != nil {
		uid = userID.(uint)
	}
	user, err := c.userService.Update(&uid, "", ctx.ClientIP(), uint(id),req.Name, req.Role, req.Status)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.APIResponse{Success: false, Message: "failed to update user", Error: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, dto.APIResponse{Success: true, Message: "user updated successfully", Data: gin.H{"user": user}})
}

func (c *UserController) DeleteUser(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))
	userID, _ := ctx.Get("user_id")
	var uid uint
	if userID != nil {
		uid = userID.(uint)
	}
	if err := c.userService.Delete(&uid, "", ctx.ClientIP(), uint(id)); err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.APIResponse{Success: false, Message: "failed to delete user", Error: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, dto.APIResponse{Success: true, Message: "user deleted successfully"})
}
