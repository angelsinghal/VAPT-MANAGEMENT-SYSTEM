package dto

type CreateChecklistRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

type UpdateChecklistRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}
