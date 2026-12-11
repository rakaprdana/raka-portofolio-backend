package repositories

import (
	"context"
	userRepo "raka-portofolio-backend/repositories/user"

	"gorm.io/gorm"
)

type Registry struct {
	db *gorm.DB
}

type IRepositoryRegistry interface {
	Transaction(ctx context.Context, fn func(txRepo IRepositoryRegistry) error) error
	GetUser() userRepo.IUserRepository
}

func NewRepositoryRegistry(db *gorm.DB) IRepositoryRegistry {
	return &Registry{
		db: db,
	}
}

func (r *Registry) Transaction(
	ctx context.Context,
	fn func(txRepo IRepositoryRegistry) error,
) error {
	return r.db.
		WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {
			return fn(NewRepositoryRegistry(tx))
		})
}

func (r *Registry) GetUser() userRepo.IUserRepository {
	return userRepo.NewUserRepository(r.db)
}
