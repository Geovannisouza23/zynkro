package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"zynkro-backend/internal/application/usecases"
	"zynkro-backend/internal/interfaces/http/dto"
)

type AuthHandler struct {
	registerUC *usecases.RegisterUserUseCase
	loginUC    *usecases.LoginUserUseCase
}

func NewAuthHandler(registerUC *usecases.RegisterUserUseCase, loginUC *usecases.LoginUserUseCase) *AuthHandler {
	return &AuthHandler{registerUC: registerUC, loginUC: loginUC}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.registerUC.Execute(c.Request.Context(), usecases.RegisterUserInput{
		Name:     req.Name,
		Email:    req.Email,
		Company:  req.Company,
		Password: req.Password,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, dto.AuthResponse{
		Token: result.Token,
		User: dto.AuthUser{
			ID:      result.User.ID,
			Name:    result.User.Name,
			Email:   result.User.Email,
			Company: result.User.Company,
		},
		Message: "Registration successful",
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.loginUC.Execute(c.Request.Context(), usecases.LoginUserInput{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.AuthResponse{
		Token: result.Token,
		User: dto.AuthUser{
			ID:      result.User.ID,
			Name:    result.User.Name,
			Email:   result.User.Email,
			Company: result.User.Company,
		},
		Message: "Login successful",
	})
}
