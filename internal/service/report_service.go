package service

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"time"

	"github.com/angel/vapt-management-system/config"
	"github.com/angel/vapt-management-system/internal/model"
	"github.com/angel/vapt-management-system/internal/repository"
)

// reportTemplateData holds all values injected into the HTML report template.
type reportTemplateData struct {
	TaskTitle       string
	AuditorName     string
	ReviewerName    string
	Summary         string
	Findings        string
	Recommendations string
	GeneratedAt     string
}

// reportHTMLTemplate is the HTML template used to render the VAPT report.
const reportHTMLTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8"/>
<meta name="viewport" content="width=device-width, initial-scale=1.0"/>
<title>VAPT Report – {{.TaskTitle}}</title>
<style>
  body { font-family: Arial, sans-serif; margin: 40px; color: #1a1a2e; line-height: 1.7; }
  h1 { color: #16213e; border-bottom: 3px solid #0f3460; padding-bottom: 8px; }
  h2 { color: #0f3460; margin-top: 32px; }
  .meta { background: #f0f4ff; border-left: 4px solid #0f3460; padding: 12px 20px; margin: 20px 0; border-radius: 4px; }
  .meta p { margin: 4px 0; }
  .section { background: #fff; border: 1px solid #dde4f0; border-radius: 8px; padding: 20px 24px; margin-top: 16px; white-space: pre-wrap; }
  footer { margin-top: 48px; text-align: center; font-size: 0.85em; color: #888; }
</style>
</head>
<body>
<h1>VAPT Report</h1>
<div class="meta">
  <p><strong>Task:</strong> {{.TaskTitle}}</p>
  <p><strong>Auditor:</strong> {{.AuditorName}}</p>
  <p><strong>Reviewer:</strong> {{.ReviewerName}}</p>
  <p><strong>Generated At:</strong> {{.GeneratedAt}}</p>
</div>

<h2>Executive Summary</h2>
<div class="section">{{.Summary}}</div>

<h2>Findings</h2>
<div class="section">{{.Findings}}</div>

<h2>Recommendations</h2>
<div class="section">{{.Recommendations}}</div>

<footer>Confidential – VAPT Management System</footer>
</body>
</html>`

// ReportService handles report creation, update, and retrieval.
type ReportService struct {
	cfg                 *config.Config
	reportRepo          *repository.ReportRepository
	taskRepo            *repository.TaskRepository
	userRepo            *repository.UserRepository
	fileMetadataRepo    *repository.FileMetadataRepository
	auditLogService     *AuditLogService
	notificationService *NotificationService
}

func NewReportService(
	cfg *config.Config,
	reportRepo *repository.ReportRepository,
	taskRepo *repository.TaskRepository,
	userRepo *repository.UserRepository,
	fileMetadataRepo *repository.FileMetadataRepository,
	auditLogService *AuditLogService,
	notificationService *NotificationService,
) *ReportService {
	return &ReportService{
		cfg:                 cfg,
		reportRepo:          reportRepo,
		taskRepo:            taskRepo,
		userRepo:            userRepo,
		fileMetadataRepo:    fileMetadataRepo,
		auditLogService:     auditLogService,
		notificationService: notificationService,
	}
}

// CreateOrUpdateReport generates an HTML report from the provided fields, persists it as a file,
// and creates or updates the Report DB record. If a report already exists for the task the old
// file + metadata are cleaned up atomically.
func (s *ReportService) CreateOrUpdateReport(
	performerID uint,
	performerName string,
	ipAddress string,
	taskID uint,
	summary, findings, recommendations string,
) (*model.Report, error) {
	if summary == "" && findings == "" && recommendations == "" {
		return nil, errors.New("at least one of summary, findings, or recommendations is required")
	}

	task, err := s.taskRepo.GetByID(taskID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, errors.New("task not found")
	}

	if task.Status != "ASSIGNED" && task.Status != "IN_PROGRESS" && task.Status != "CHANGES_REQUESTED" {
		return nil, fmt.Errorf("cannot create/update report for task in status %s", task.Status)
	}

	// Resolve auditor and reviewer names from the task fields (already denormalized).
	auditorName := task.AssignedAuditorName
	if auditorName == "" {
		auditorName = "N/A"
	}
	reviewerName := task.AssignedReviewerName
	if reviewerName == "" {
		reviewerName = "N/A"
	}

	// Render HTML report.
	tmpl, err := template.New("report").Parse(reportHTMLTemplate)
	if err != nil {
		return nil, fmt.Errorf("failed to parse report template: %w", err)
	}
	data := reportTemplateData{
		TaskTitle:       task.Title,
		AuditorName:     auditorName,
		ReviewerName:    reviewerName,
		Summary:         summary,
		Findings:        findings,
		Recommendations: recommendations,
		GeneratedAt:     time.Now().Format("02 Jan 2006, 15:04 MST"),
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("failed to render report template: %w", err)
	}

	// Persist generated file to disk.
	subDir := filepath.Join("tasks", fmt.Sprintf("task_%d", task.ID), "reports")
	targetDir := filepath.Join(s.cfg.App.UploadDir, subDir)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create report directory: %w", err)
	}

	secureFilename := fmt.Sprintf("report_%d_%d.html", task.ID, time.Now().UnixNano())
	filePath := filepath.Join(targetDir, secureFilename)
	if err := os.WriteFile(filePath, buf.Bytes(), 0644); err != nil {
		return nil, fmt.Errorf("failed to write report file: %w", err)
	}

	// Save FileMetadata record.
	meta := &model.FileMetadata{
		FileName:         secureFilename,
		OriginalFileName: fmt.Sprintf("report_%s.html", task.Title),
		FilePath:         filePath,
		FileType:         "text/html",
		FileSize:         int64(buf.Len()),
		CreatedAt:        time.Now(),
	}
	if err := s.fileMetadataRepo.Create(meta); err != nil {
		_ = os.Remove(filePath)
		return nil, fmt.Errorf("failed to save file metadata: %w", err)
	}

	// Check if a report already exists for this task.
	existing, err := s.reportRepo.GetLatestByTaskID(taskID)
	if err != nil {
		_ = s.fileMetadataRepo.Delete(meta.ID)
		_ = os.Remove(filePath)
		return nil, err
	}

	var report *model.Report
	var actionType string
	var oldReport *model.Report

	if existing != nil {
		// Update path – clean up old file.
		oldReportVal := *existing
		oldReport = &oldReportVal

		if existing.FileMetadataID != nil {
			oldMeta, ferr := s.fileMetadataRepo.GetByID(*existing.FileMetadataID)
			if ferr == nil && oldMeta != nil {
				_ = s.fileMetadataRepo.Delete(oldMeta.ID)
				_ = os.Remove(oldMeta.FilePath)
			}
		}

		existing.Summary = summary
		existing.Findings = findings
		existing.Recommendations = recommendations
		existing.FileMetadataID = &meta.ID
		existing.UpdatedAt = time.Now()

		if err := s.reportRepo.Update(existing); err != nil {
			return nil, err
		}
		report = existing
		actionType = "Report Updated"
	} else {
		// Create path.
		report = &model.Report{
			TaskID:          taskID,
			Summary:         summary,
			Findings:        findings,
			Recommendations: recommendations,
			FileMetadataID:  &meta.ID,
			GeneratedBy:     performerID,
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}
		if err := s.reportRepo.Create(report); err != nil {
			_ = s.fileMetadataRepo.Delete(meta.ID)
			_ = os.Remove(filePath)
			return nil, err
		}
		actionType = "Report Created"
	}

	// Transition task to IN_PROGRESS if still ASSIGNED.
	if task.Status == "ASSIGNED" {
		task.Status = "IN_PROGRESS"
		task.UpdatedAt = time.Now()
		_ = s.taskRepo.Update(task)
		_ = s.auditLogService.Log(&performerID, performerName, "Task Status Updated", "tasks", task.ID, "ASSIGNED", "IN_PROGRESS", ipAddress)
	}

	// Reload with preloads.
	if dbReport, err := s.reportRepo.GetByID(report.ID); err == nil && dbReport != nil {
		report = dbReport
	}

	var oldVal any
	if oldReport != nil {
		oldVal = *oldReport
	}
	_ = s.auditLogService.Log(&performerID, performerName, actionType, "reports", report.ID, oldVal, *report, ipAddress)

	return report, nil
}

// GetLatestReport returns the most recent report for a task.
func (s *ReportService) GetLatestReport(taskID uint) (*model.Report, error) {
	return s.reportRepo.GetLatestByTaskID(taskID)
}

// GetReportByID returns a single report by its primary key.
func (s *ReportService) GetReportByID(id uint) (*model.Report, error) {
	return s.reportRepo.GetByID(id)
}
