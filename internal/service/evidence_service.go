package service

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/angel/vapt-management-system/config"
	"github.com/angel/vapt-management-system/internal/model"
	"github.com/angel/vapt-management-system/internal/repository"
)

type EvidenceService struct {
	cfg              *config.Config
	evidenceRepo     *repository.EvidenceRepository
	taskRepo         *repository.TaskRepository
	checklistRepo    *repository.ChecklistRepository
	fileMetadataRepo *repository.FileMetadataRepository
	auditLogService  *AuditLogService
	userRepo         *repository.UserRepository
}

func NewEvidenceService(
	cfg *config.Config,
	evidenceRepo *repository.EvidenceRepository,
	taskRepo *repository.TaskRepository,
	checklistRepo *repository.ChecklistRepository,
	fileMetadataRepo *repository.FileMetadataRepository,
	auditLogService *AuditLogService,
	userRepo *repository.UserRepository,
) *EvidenceService {
	return &EvidenceService{
		cfg:              cfg,
		evidenceRepo:     evidenceRepo,
		taskRepo:         taskRepo,
		checklistRepo:    checklistRepo,
		fileMetadataRepo: fileMetadataRepo,
		auditLogService:  auditLogService,
		userRepo: userRepo,
	}
}

func randString(n int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = charset[b[i]%byte(len(charset))]
	}
	return string(b)
}

func (s *EvidenceService) UploadProof(performerID uint, ipAddress string, checklistID uint, taskId uint, originalFilename string, contentType string, fileSize int64, fileReader io.Reader) (*model.Evidence, error) {
	performer,err := s.userRepo.GetByID(performerID)
	if err!=nil {
		return nil,errors.New("user not found")
	}
	// 1. Fetch and validate checklist item
	checklist, err := s.checklistRepo.GetByID(checklistID)
	if err != nil {
		return nil, err
	}
	if checklist == nil {
		return nil, errors.New("checklist item not found")
	}

	// 2. Fetch task and validate status
	task, err := s.taskRepo.GetByID(taskId)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, errors.New("associated task not found")
	}

	// Task must be in ASSIGNED, IN_PROGRESS, or CHANGES_REQUESTED
	if task.Status != "ASSIGNED" && task.Status != "IN_PROGRESS" && task.Status != "CHANGES_REQUESTED" {
		return nil, fmt.Errorf("cannot upload proof for task in status %s", task.Status)
	}

	// 3. Validate file size
	maxSize := int64(s.cfg.Storage.MaxFileSizeMB) * 1024 * 1024
	if fileSize > maxSize {
		return nil, fmt.Errorf("file size %d bytes exceeds maximum allowed %d bytes", fileSize, maxSize)
	}

	// 4. Validate extension
	ext := strings.ToLower(filepath.Ext(originalFilename))
	allowed := []string{".pdf", ".docx", ".png", ".jpg", ".jpeg"}
	isAllowed := false
	for _, a := range allowed {
		if a == ext {
			isAllowed = true
			break
		}
	}
	if !isAllowed {
		return nil, fmt.Errorf("file extension %s is not allowed (allowed: PDF, DOCX, PNG, JPG, JPEG)", ext)
	}

	// 5. Ensure directory exists
	// uploads/tasks/task_<id>/proofs/
	subDir := filepath.Join("tasks", fmt.Sprintf("task_%d", task.ID), "proofs")
	targetDir := filepath.Join(s.cfg.App.UploadDir, subDir)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return nil, fmt.Errorf("create proofs directory: %w", err)
	}

	// 6. Generate secure filename
	secureFilename := fmt.Sprintf("%d_%s%s", time.Now().UnixNano(), randString(8), ext)
	filePath := filepath.Join(targetDir, secureFilename)

	// Save to disk
	out, err := os.Create(filePath)
	if err != nil {
		return nil, fmt.Errorf("create file on disk: %w", err)
	}
	defer out.Close()

	if _, err := io.Copy(out, fileReader); err != nil {
		_ = os.Remove(filePath)
		return nil, fmt.Errorf("write file content to disk: %w", err)
	}

	// 7. Save file metadata
	meta := &model.FileMetadata{
		FileName:         secureFilename,
		OriginalFileName: originalFilename,
		FilePath:         filePath,
		FileType:         contentType,
		FileSize:         fileSize,
		CreatedAt:        time.Now(),
	}

	if err := s.fileMetadataRepo.Create(meta); err != nil {
		_ = os.Remove(filePath)
		return nil, fmt.Errorf("save file metadata to database: %w", err)
	}

	// 8. Save checklist proof record
	proof := &model.Evidence{
		ChecklistID:    &checklistID,
		FileMetadataID: meta.ID,
		UploadedBy:     performerID,
		CreatedAt:      time.Now(),
	}

	if err := s.evidenceRepo.Create(proof); err != nil {
		_ = s.fileMetadataRepo.Delete(meta.ID)
		_ = os.Remove(filePath)
		return nil, fmt.Errorf("save checklist proof to database: %w", err)
	}

	// Preload proof associations
	preloaded, err := s.evidenceRepo.GetByID(proof.ID)
	if err == nil && preloaded != nil {
		proof = preloaded
	}

	// 10. Log Action
	_ = s.auditLogService.Log(&performerID, performer.Name, "Proof Uploaded", "checklist_proofs", proof.ID, nil, proof, ipAddress)

	return proof, nil
}

func (s *EvidenceService) GetProofByID(id uint) (*model.Evidence, error) {
	return s.evidenceRepo.GetByID(id)
}

func (s *EvidenceService) DeleteProof(performerID uint, ipAddress string, id uint) error {
	performer, err := s.userRepo.GetByID(performerID)
	if err!=nil{
		return errors.New("user not found")
	}
	proof, err := s.evidenceRepo.GetByID(id)
	if err != nil {
		return err
	}
	if proof == nil {
		return errors.New("proof not found")
	}

	// Delete checklist proof record
	if err := s.evidenceRepo.Delete(id); err != nil {
		return err
	}

	// Delete file metadata
	// if proof.FileMetadataID > 0 {
	// 	meta, err := s.fileMetadataRepo.GetByID(proof.FileMetadataID)
	// 	if err == nil && meta != nil {
	// 		_ = s.fileMetadataRepo.Delete(meta.ID)
	// 		// Remove from filesystem
	// 		_ = os.Remove(meta.FilePath)
	// 	}
	// }

	_ = s.auditLogService.Log(&performerID, performer.Name, "Proof Deleted", "checklist_proofs", id, proof, nil, ipAddress)

	return nil
}

func (s *EvidenceService) ListProofsByChecklist(checklistID uint) ([]model.Evidence, error) {
	return s.evidenceRepo.ListByChecklistID(checklistID)
}

func (s *EvidenceService) ListProofsByTask(taskID uint) ([]model.Evidence, error) {
	return s.evidenceRepo.ListByTaskID(taskID)
}

func (s *EvidenceService) GetFileMetadata(id uint) (*model.FileMetadata, error) {
	return s.fileMetadataRepo.GetByID(id)
}
