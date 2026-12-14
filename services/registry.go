package services

import (
	"raka-portofolio-backend/repositories"
	itemProject "raka-portofolio-backend/services/item-project"
	user "raka-portofolio-backend/services/user"
)

type Registry struct {
	repositories repositories.IRepositoryRegistry
}

type IServiceRegistry interface {
	GetUser() user.IUserService
	GetItemProject() itemProject.IItemProjectService
}

func NewServiceRegistry(repositories repositories.IRepositoryRegistry) IServiceRegistry {
	return &Registry{
		repositories: repositories,
	}
}

func (r *Registry) GetUser() user.IUserService {
	return user.NewUserService(r.repositories)
}

func (r *Registry) GetItemProject() itemProject.IItemProjectService {
	return itemProject.NewItemProjecService(r.repositories)
}
