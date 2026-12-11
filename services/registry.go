package services

import (
	"raka-portofolio-backend/repositories"
	user "raka-portofolio-backend/services/user"
)

type Registry struct {
	repositories repositories.IRepositoryRegistry
}

type IServiceRegistry interface {
	GetUser() user.IUserService
}

func NewServiceRegistry(repositories repositories.IRepositoryRegistry) IServiceRegistry {
	return &Registry{
		repositories: repositories,
	}
}

func (r *Registry) GetUser() user.IUserService {
	return user.NewUserService(r.repositories)
}
