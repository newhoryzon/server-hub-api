package repository

import "server-hub-api/internal/domain"

type UserRepository interface {
	Create(user *domain.User) error
	FindByID(id int64) (*domain.User, error)
	FindAll() ([]domain.User, error)
}
