package controller

import (
	"github.com/Zanned-Amir/go-auth-service/internal/app/service"
	"github.com/gin-gonic/gin"
)

type AppController struct {
	appService *service.AppService
}

func NewAppController(appService *service.AppService) *AppController {
	return &AppController{appService: appService}
}

func (c *AppController) HealthCheck(ctx *gin.Context) {
	ctx.JSON(200, gin.H{"status": "OK"})
}
