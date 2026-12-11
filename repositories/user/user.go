package repositories

import (
	"context"
	"errors"
	commErr "raka-portofolio-backend/common/errors"
	constErr "raka-portofolio-backend/constants/errors"
	"raka-portofolio-backend/domains/models"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

type IUserRepository interface {
	FindByUsername(context.Context, string) (*models.User, error)
}

func NewUserRepository(db *gorm.DB) IUserRepository {
	return &UserRepository{
		db: db,
	}
}

func (u *UserRepository) FindByUsername(ctx context.Context, username string) (*models.User, error) {
	var user models.User
	err := u.db.
		WithContext(ctx).
		Where("username = ?", username).
		First(&user).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, constErr.ErrUserNotFound
		}

		return nil, commErr.WrapError(constErr.ErrSQLError)
	}

	return &user, nil
}
