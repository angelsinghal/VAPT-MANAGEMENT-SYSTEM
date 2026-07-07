package controller

import (
	"net/http"
	"strconv"

	"github.com/angel/vapt-management-system/internal/dto"
	"github.com/angel/vapt-management-system/internal/service"
	"github.com/gin-gonic/gin"
)

type ReviewController struct {
	reviewService *service.ReviewService
}

func NewReviewController(reviewService *service.ReviewService) *ReviewController {
	return &ReviewController{reviewService: reviewService}
}

func (c *ReviewController) CreateReview(ctx *gin.Context) {
	taskID, _ := strconv.Atoi(ctx.Param("id"))
	var req struct {
		Comments string `json:"comments" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.APIResponse{Success: false, Message: "validation failed", Error: err.Error()})
		return
	}
	userID, _ := ctx.Get("user_id")
	// For simplicity, treat taskID as reportID
	review, err := c.reviewService.CreateReview(userID.(uint), "", ctx.ClientIP(), uint(taskID), req.Comments)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.APIResponse{Success: false, Message: "failed to create review", Error: err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, dto.APIResponse{Success: true, Message: "review created", Data: gin.H{"review": review}})
}

func (c *ReviewController) GetReviews(ctx *gin.Context) {
	taskID, _ := strconv.Atoi(ctx.Param("id"))
	reviews, err := c.reviewService.GetReviewHistory(uint(taskID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.APIResponse{Success: false, Message: "failed to fetch reviews", Error: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, dto.APIResponse{Success: true, Message: "reviews retrieved", Data: gin.H{"reviews": reviews}})
}

func (c *ReviewController) UpdateReview(ctx *gin.Context) {
	var req struct {
		ReviewID uint   `json:"review_id" binding:"required"`
		Comments string `json:"comments" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.APIResponse{Success: false, Message: "validation failed", Error: err.Error()})
		return
	}
	updated, err := c.reviewService.UpdateReview(req.ReviewID, req.Comments)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.APIResponse{Success: false, Message: "failed to update review", Error: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, dto.APIResponse{Success: true, Message: "review updated", Data: gin.H{"review": updated}})
}