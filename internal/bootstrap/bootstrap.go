package bootstrap

import (
	"github.com/Zanned-Amir/go-auth-service/internal/app"
	appCtrl "github.com/Zanned-Amir/go-auth-service/internal/app/controller"
	appSvc "github.com/Zanned-Amir/go-auth-service/internal/app/service"
	authCtrl "github.com/Zanned-Amir/go-auth-service/internal/auth/controller"
	authSvc "github.com/Zanned-Amir/go-auth-service/internal/auth/service"
	usersCtrl "github.com/Zanned-Amir/go-auth-service/internal/users/controller"
	usersSvc "github.com/Zanned-Amir/go-auth-service/internal/users/service"
)

type Container struct {
	App *app.App
	// Services
	AppService   *appSvc.AppService
	AuthService  *authSvc.AuthService
	UsersService *usersSvc.UsersService
	// Controllers
	AuthController  *authCtrl.AuthController
	AppController   *appCtrl.AppController
	UsersController *usersCtrl.UsersController
}

func New(a *app.App) *Container {
	// Services
	appSvc := appSvc.NewAppService(a.Config, a.Log)
	authSvc := authSvc.NewAuthService(a)
	usersSvc := usersSvc.NewUsersService()
	// Controllers
	appCtrl := appCtrl.NewAppController(appSvc)
	authCtrl := authCtrl.NewAuthController(authSvc)
	usersCtrl := usersCtrl.NewUsersController(usersSvc)

	return &Container{
		App:             a,
		AppService:      appSvc,
		AuthService:     authSvc,
		UsersService:    usersSvc,
		AppController:   appCtrl,
		AuthController:  authCtrl,
		UsersController: usersCtrl,
	}
}
