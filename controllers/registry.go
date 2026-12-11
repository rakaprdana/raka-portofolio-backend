package controllers

import (
	user "raka-portofolio-backend/controllers/user"
	"raka-portofolio-backend/services"
)

type Registry struct {
	services services.IServiceRegistry
}

type IControllerRegistry interface {
	GetUserController() user.IUserController
}

func NewControllerRegistry(services services.IServiceRegistry) IControllerRegistry {
	return &Registry{
		services: services,
	}
}

func (r *Registry) GetUserController() user.IUserController {
	return user.NewUserController(r.services)
}
