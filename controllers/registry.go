package controllers

import (
	itemProject "raka-portofolio-backend/controllers/item-project"
	user "raka-portofolio-backend/controllers/user"
	"raka-portofolio-backend/services"
)

type Registry struct {
	services services.IServiceRegistry
}

type IControllerRegistry interface {
	GetUserController() user.IUserController
	GetItemProjectController() itemProject.IItemProjectController
}

func NewControllerRegistry(services services.IServiceRegistry) IControllerRegistry {
	return &Registry{
		services: services,
	}
}

func (r *Registry) GetUserController() user.IUserController {
	return user.NewUserController(r.services)
}

func (r *Registry) GetItemProjectController() itemProject.IItemProjectController {
	return itemProject.NewItemProjectController(r.services)
}
