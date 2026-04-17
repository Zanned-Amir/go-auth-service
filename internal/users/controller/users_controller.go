package controller

import (
	userSvc "github.com/Zanned-Amir/go-auth-service/internal/users/service"
)

type UsersController struct {
	usersService *userSvc.UsersService
}

func NewUsersController(usersService *userSvc.UsersService) *UsersController {
	return &UsersController{
		usersService: usersService,
	}
}
