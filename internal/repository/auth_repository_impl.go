package repository

import (
	"github.com/seccret404/Absensi-BE-with-Golang/internal/domain"
	"github.com/seccret404/Absensi-BE-with-Golang/pkg/database"
)

type AuthRepositoryImpl struct{}

// CreateUser implements AuthRepository.
func (a *AuthRepositoryImpl) CreateUser(user *domain.User) error {
	return database.DB.Create(user).Error
}

// GetUserByEmail implements AuthRepository.
func (a *AuthRepositoryImpl) GetUserByEmail(email string) (*domain.User, error) {
	var user domain.User

	result := database.DB.Where("email = ?", email).First(&user)

	return &user, result.Error
}

func NewAuthRepository() AuthRepository {
	return &AuthRepositoryImpl{}
}
