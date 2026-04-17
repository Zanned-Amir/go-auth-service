package controller

import (
	"github.com/Zanned-Amir/go-auth-service/internal/auth/service"
)

type AuthController struct {
	authService *service.AuthService
}

func NewAuthController(authService *service.AuthService) *AuthController {
	return &AuthController{authService: authService}
}
