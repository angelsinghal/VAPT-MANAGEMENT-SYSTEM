package controller

import (
	"net/http"
	"strconv"

	"github.com/angel/vapt-management-system/internal/dto"
	"github.com/angel/vapt-management-system/internal/service"
	"github.com/gin-gonic/gin"
)

type EvidenceController struct {
	evidenceService *service.EvidenceService
}

func NewEvidenceController(evidenceService *service.EvidenceService) *EvidenceController {
	return &EvidenceController{evidenceService: evidenceService}
}

func (c *EvidenceController) UploadEvidence(ctx *gin.Context) {
	taskID, _ := strconv.Atoi(ctx.Param("id"))
	checkListID, _ := strconv.Atoi(ctx.Param("checklistId"))
	file, err := ctx.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.APIResponse{Success: false, Message: "file is required"})
		return
	}
	opened, err := file.Open()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.APIResponse{Success: false, Message: "failed to read file"})
		return
	}
	defer opened.Close()
	content := make([]byte, file.Size)
	if _, err := opened.Read(content); err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.APIResponse{Success: false, Message: "failed to read file"})
		return
	}
	userID, _ := ctx.Get("user_id")
	evidence, err := c.evidenceService.UploadProof(userID.(uint), ctx.ClientIP(),uint(checkListID),uint(taskID), file.Filename, "", file.Size, opened)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.APIResponse{Success: false, Message: "failed to upload evidence", Error: err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, dto.APIResponse{Success: true, Message: "evidence uploaded successfully", Data: gin.H{"evidence": evidence}})
}

func (c *EvidenceController) ListEvidence(ctx *gin.Context) {
	taskID, _ := strconv.Atoi(ctx.Param("id"))
	items, err := c.evidenceService.ListProofsByTask(uint(taskID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.APIResponse{Success: false, Message: "failed to list evidence", Error: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, dto.APIResponse{Success: true, Message: "evidence retrieved", Data: gin.H{"evidence": items}})
}

func (c *EvidenceController) DownloadEvidence(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))
	evidence, err := c.evidenceService.GetProofByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, dto.APIResponse{Success: false, Message: "evidence not found"})
		return
	}
	metadata, err := c.evidenceService.GetFileMetadata(evidence.FileMetadataID)
	if err != nil || metadata == nil {
		ctx.JSON(http.StatusNotFound, dto.APIResponse{Success: false, Message: "file metadata not found"})
		return
	}
	ctx.FileAttachment(metadata.FilePath, metadata.OriginalFileName)
}

func (c *EvidenceController) DeleteEvidence(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))
	userID, _ := ctx.Get("user_id")
	if err := c.evidenceService.DeleteProof(userID.(uint),ctx.ClientIP(), uint(id)); err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.APIResponse{Success: false, Message: "failed to delete evidence", Error: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, dto.APIResponse{Success: true, Message: "evidence deleted successfully"})
}
