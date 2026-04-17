package routes

import (
	appCtrl "github.com/Zanned-Amir/go-auth-service/internal/app/controller"
	authCtrl "github.com/Zanned-Amir/go-auth-service/internal/auth/controller"
	"github.com/Zanned-Amir/go-auth-service/internal/bootstrap"
	"github.com/gin-gonic/gin"
)

// Auth routes
func RegisterAuthRoutes(rg *gin.RouterGroup, authController *authCtrl.AuthController) {

}

// App routes
func RegisterAppRoutes(rg *gin.RouterGroup, appController *appCtrl.AppController) {
	appRoutes := rg.Group("/")

	appRoutes.GET("/health", appController.HealthCheck)
}

// RegisterRoutes registers all application routes
func RegisterRoutes(rg *gin.RouterGroup, container *bootstrap.Container) {
	RegisterAuthRoutes(rg, container.AuthController)
	RegisterAppRoutes(rg, container.AppController)
}
