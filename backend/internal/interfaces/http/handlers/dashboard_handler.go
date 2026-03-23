package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"zynkro-backend/internal/application/services"
	"zynkro-backend/internal/interfaces/http/middleware"
)

type DashboardHandler struct{}

func NewDashboardHandler() *DashboardHandler {
	return &DashboardHandler{}
}

func (h *DashboardHandler) Insights(c *gin.Context) {
	claimsAny, exists := c.Get(middleware.AuthClaimsKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing auth claims"})
		return
	}
	claims := claimsAny.(*services.AuthClaims)

	c.JSON(http.StatusOK, gin.H{
		"welcomeMessage": "Welcome back, " + claims.Name,
		"insight":        "You may be losing 10+ hours per week using manual processes",
		"estimatedSavings": gin.H{
			"hoursPerWeek":    12,
			"costPerMonthEUR": 1600,
		},
		"modules": []gin.H{
			{"name": "CRM preview", "status": "ready"},
			{"name": "Automation preview", "status": "ready"},
			{"name": "Reports dashboard", "status": "ready"},
		},
	})
}
