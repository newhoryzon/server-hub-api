package usecase

import (
	"server-hub-api/internal/domain"
	"server-hub-api/internal/repository"
)

type UserUsecase struct {
	repo repository.UserRepository
}

func NewUserUsecase(repo repository.UserRepository) *UserUsecase {
	return &UserUsecase{repo: repo}
}

func (uc *UserUsecase) CreateUser(name, email string) error {
	user := &domain.User{
		Name:  name,
		Email: email,
	}

	return uc.repo.Create(user)
}

func (uc *UserUsecase) GetUserByID(id int64) (*domain.User, error) {
	return uc.repo.FindByID(id)
}

func (uc *UserUsecase) GetUsers() ([]domain.User, error) {
	return uc.repo.FindAll()
}
