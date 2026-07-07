package dto

type UploadEvidenceRequest struct {
	File string `json:"file" binding:"required"`
}
