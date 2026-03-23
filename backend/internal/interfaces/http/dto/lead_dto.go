package dto

type CaptureLeadRequest struct {
	Name    string `json:"name" binding:"required"`
	Email   string `json:"email" binding:"required"`
	Company string `json:"company" binding:"required"`
	Source  string `json:"source"`
}

type GenericMessageResponse struct {
	Message string `json:"message"`
}
