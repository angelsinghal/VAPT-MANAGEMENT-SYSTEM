package controller

import (
	"net/http"
	"strconv"
	"time"

	"github.com/angel/vapt-management-system/internal/dto"
	"github.com/angel/vapt-management-system/internal/model"
	"github.com/angel/vapt-management-system/internal/service"
	"github.com/gin-gonic/gin"
)

type TaskController struct {
	taskService *service.TaskService
}

func NewTaskController(taskService *service.TaskService) *TaskController {
	return &TaskController{taskService: taskService}
}

func (c *TaskController) CreateTask(ctx *gin.Context) {
	var req dto.CreateTaskRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.APIResponse{Success: false, Message: "validation failed", Error: err.Error()})
		return
	}
	var dueDate *time.Time
	if req.DueDate != "" {
		parsed, err := time.Parse(time.RFC3339, req.DueDate)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, dto.APIResponse{Success: false, Message: "invalid due_date", Error: err.Error()})
			return
		}
		dueDate = &parsed
	}
	userID, _ := ctx.Get("user_id")
	task := &model.AuditTask{Title: req.Title, Description: req.Description, Scope: req.TargetApplication, Status: req.Status, DueDate: dueDate}
	if req.AuditorID != 0 {
		task.AssignedAuditorID = &req.AuditorID
	}
	if req.ReviewerID != 0 {
		task.AssignedReviewerID = &req.ReviewerID
	}
	if err := c.taskService.Create(userID.(uint), "", ctx.ClientIP(), task); err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.APIResponse{Success: false, Message: "failed to create task", Error: err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, dto.APIResponse{Success: true, Message: "task created successfully", Data: gin.H{"task": task}})
}

func (c *TaskController) GetTask(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))
	task, err := c.taskService.GetByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, dto.APIResponse{Success: false, Message: "task not found", Error: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, dto.APIResponse{Success: true, Message: "task retrieved", Data: gin.H{"task": task}})
}

func (c *TaskController) ListTasks(ctx *gin.Context) {
	status := ctx.Query("status")
	priority := ctx.Query("priority")
	auditorIDStr := ctx.Query("auditor_id")
	reviewerIDStr := ctx.Query("reviewer_id")
	startDate := ctx.Query("start_date")
	endDate := ctx.Query("end_date")
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	sortBy := ctx.DefaultQuery("sort_by", "created_at")
	order := ctx.DefaultQuery("order", "desc")

	var auditorID, reviewerID *uint
	if auditorIDStr != "" {
		id, _ := strconv.Atoi(auditorIDStr)
		if id > 0 {
			uid := uint(id)
			auditorID = &uid
		}
	}
	if reviewerIDStr != "" {
		id, _ := strconv.Atoi(reviewerIDStr)
		if id > 0 {
			uid := uint(id)
			reviewerID = &uid
		}
	}

	tasks, total, err := c.taskService.List(status, priority, auditorID, reviewerID, startDate, endDate, page, limit, sortBy, order)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.APIResponse{Success: false, Message: "failed to list tasks", Error: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, dto.APIResponse{Success: true, Message: "tasks retrieved", Data: gin.H{"tasks": tasks, "total": total}})
}

func (c *TaskController) AssignAuditor(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))
	var req dto.AssignAuditorRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.APIResponse{Success: false, Message: "validation failed", Error: err.Error()})
		return
	}
	userID, _ := ctx.Get("user_id")
	if _, err := c.taskService.UpdateTask(userID.(uint), "", ctx.ClientIP(), uint(id), "", "", "", "", nil, &req.AuditorID, nil); err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.APIResponse{Success: false, Message: "failed to assign auditor", Error: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, dto.APIResponse{Success: true, Message: "auditor assigned successfully"})
}

func (c *TaskController) AssignReviewer(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))
	var req dto.AssignReviewerRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.APIResponse{Success: false, Message: "validation failed", Error: err.Error()})
		return
	}
	userID, _ := ctx.Get("user_id")
	if _, err := c.taskService.UpdateTask(userID.(uint), "", ctx.ClientIP(), uint(id), "", "", "", "", nil, nil, &req.ReviewerID); err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.APIResponse{Success: false, Message: "failed to assign reviewer", Error: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, dto.APIResponse{Success: true, Message: "reviewer assigned successfully"})
}