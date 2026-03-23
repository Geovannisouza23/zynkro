package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"zynkro-backend/internal/application/usecases"
	"zynkro-backend/internal/interfaces/http/dto"
)

type LeadHandler struct {
	captureLeadUC *usecases.CaptureLeadUseCase
}

func NewLeadHandler(captureLeadUC *usecases.CaptureLeadUseCase) *LeadHandler {
	return &LeadHandler{captureLeadUC: captureLeadUC}
}

func (h *LeadHandler) Capture(c *gin.Context) {
	var req dto.CaptureLeadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	source := req.Source
	if source == "" {
		source = "marketing"
	}

	if err := h.captureLeadUC.Execute(c.Request.Context(), usecases.CaptureLeadInput{
		Name:    req.Name,
		Email:   req.Email,
		Company: req.Company,
		Source:  source,
	}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, dto.GenericMessageResponse{Message: "Lead captured"})
}
