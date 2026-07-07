package controller

import (
	"net/http"
	"strconv"

	"github.com/angel/vapt-management-system/internal/dto"
	"github.com/angel/vapt-management-system/internal/service"
	"github.com/gin-gonic/gin"
)

// ReportController exposes the three report endpoints:
//   POST  /tasks/:id/reports        – CreateOrUpdateReport
//   GET   /tasks/:id/report         – GetTaskReport
//   GET   /reports/:id/download     – DownloadReport

type ReportController struct {
	reportService *service.ReportService
}

func NewReportController(reportService *service.ReportService) *ReportController {
	return &ReportController{reportService: reportService}
}

// CreateOrUpdateReport handles POST /tasks/:id/reports
// Accepts JSON body with summary, findings, recommendations.
// Generates an HTML report file from a template and persists / updates the record.
func (c *ReportController) CreateOrUpdateReport(ctx *gin.Context) {
	taskID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil || taskID <= 0 {
		ctx.JSON(http.StatusBadRequest, dto.APIResponse{Success: false, Message: "invalid task id"})
		return
	}

	var req struct {
		Summary         string `json:"summary"`
		Findings        string `json:"findings"`
		Recommendations string `json:"recommendations"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.APIResponse{Success: false, Message: "invalid request body", Error: err.Error()})
		return
	}

	userID, _ := ctx.Get("user_id")
	userName, _ := ctx.Get("user_name")
	performerName, _ := userName.(string)

	report, err := c.reportService.CreateOrUpdateReport(
		userID.(uint),
		performerName,
		ctx.ClientIP(),
		uint(taskID),
		req.Summary,
		req.Findings,
		req.Recommendations,
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.APIResponse{Success: false, Message: "failed to create/update report", Error: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, dto.APIResponse{Success: true, Message: "report saved successfully", Data: gin.H{"report": report}})
}

// GetTaskReport handles GET /tasks/:id/report
// Returns the latest report for the given task.
func (c *ReportController) GetTaskReport(ctx *gin.Context) {
	taskID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil || taskID <= 0 {
		ctx.JSON(http.StatusBadRequest, dto.APIResponse{Success: false, Message: "invalid task id"})
		return
	}

	report, err := c.reportService.GetLatestReport(uint(taskID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.APIResponse{Success: false, Message: "failed to fetch report", Error: err.Error()})
		return
	}
	if report == nil {
		ctx.JSON(http.StatusNotFound, dto.APIResponse{Success: false, Message: "no report found for this task"})
		return
	}

	ctx.JSON(http.StatusOK, dto.APIResponse{Success: true, Message: "report retrieved", Data: gin.H{"report": report}})
}

// DownloadReport handles GET /reports/:id/download
// Streams the generated report file to the client.
func (c *ReportController) DownloadReport(ctx *gin.Context) {
	reportID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil || reportID <= 0 {
		ctx.JSON(http.StatusBadRequest, dto.APIResponse{Success: false, Message: "invalid report id"})
		return
	}

	report, err := c.reportService.GetReportByID(uint(reportID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.APIResponse{Success: false, Message: "failed to fetch report", Error: err.Error()})
		return
	}
	if report == nil {
		ctx.JSON(http.StatusNotFound, dto.APIResponse{Success: false, Message: "report not found"})
		return
	}
	if report.FileMetadata == nil {
		ctx.JSON(http.StatusNotFound, dto.APIResponse{Success: false, Message: "report file not found"})
		return
	}

	ctx.FileAttachment(report.FileMetadata.FilePath, report.FileMetadata.OriginalFileName)
}
