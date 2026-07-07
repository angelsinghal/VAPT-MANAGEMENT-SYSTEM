package controller

import (
	"net/http"
	"strconv"
	"time"

	"github.com/angel/vapt-management-system/internal/dto"
	"github.com/angel/vapt-management-system/internal/service"
	"github.com/gin-gonic/gin"
)

type AuditLogController struct {
	auditLogService *service.AuditLogService
}

func NewAuditLogController(auditLogService *service.AuditLogService) *AuditLogController {
	return &AuditLogController{auditLogService: auditLogService}
}

func (c *AuditLogController) ListLogs(ctx *gin.Context) {
	actionType := ctx.Query("action_type")
	userIDStr := ctx.Query("user_id")
	startDate := ctx.Query("start_date")
	endDate := ctx.Query("end_date")
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	sortBy := ctx.DefaultQuery("sort_by", "timestamp")
	order := ctx.DefaultQuery("order", "desc")

	var userID *uint
	if userIDStr != "" {
		id, _ := strconv.Atoi(userIDStr)
		if id > 0 {
			uid := uint(id)
			userID = &uid
		}
	}

	var parsedStartDate, parsedEndDate *time.Time
	if startDate != "" {
		if t, err := time.Parse("2006-01-02", startDate); err == nil {
			parsedStartDate = &t
		}
	}
	if endDate != "" {
		if t, err := time.Parse("2006-01-02", endDate); err == nil {
			t = t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			parsedEndDate = &t
		}
	}

	logs, total, err := c.auditLogService.List(userID, actionType, parsedStartDate, parsedEndDate, page, limit, sortBy, order)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.APIResponse{Success: false, Message: "failed to retrieve audit logs", Error: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, dto.APIResponse{Success: true, Message: "audit logs retrieved", Data: gin.H{"logs": logs, "total": total}})
}
