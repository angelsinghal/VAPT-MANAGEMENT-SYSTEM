package controller

import (
	"net/http"
	"github.com/angel/vapt-management-system/internal/dto"
	"github.com/angel/vapt-management-system/internal/service"
	"github.com/gin-gonic/gin"
)

type ChecklistController struct {
	checklistService *service.ChecklistService
}

func NewChecklistController(checklistService *service.ChecklistService) *ChecklistController {
	return &ChecklistController{checklistService: checklistService}
}

func (c *ChecklistController) ListChecklist(ctx *gin.Context) {
	items, err := c.checklistService.List()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.APIResponse{Success: false, Message: "failed to list checklist", Error: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, dto.APIResponse{Success: true, Message: "checklist fetched", Data: gin.H{"items": items}})
}