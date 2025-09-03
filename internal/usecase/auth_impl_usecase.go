package usecase

import (
	"errors"
	"golang.org/x/crypto/bcrypt"
	"github.com/seccret404/Absensi-BE-with-Golang/internal/domain"
	"github.com/seccret404/Absensi-BE-with-Golang/internal/repository"
)

type AuthUsecaseImpl struct {
	authRepo repository.AuthRepository
}

// Login implements AuthUsecase.
func (a *AuthUsecaseImpl) Login(email, password string) (*domain.User, error) {
	user, err := a.authRepo.GetUserByEmail(email)
	if err != nil{
		return nil, errors.New("invalid email or password")
	}

	
    if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
        return nil, errors.New("invalid email or password")
    }

	return user, nil
}

// Register implements AuthUsecase.
func (a *AuthUsecaseImpl) Register(user *domain.User) error {
	 hashPassword, _ := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	 user.Password = string(hashPassword)

	 return a.authRepo.CreateUser(user)
}

func NewAuthUsecase(repo repository.AuthRepository) AuthUsecase {
	return &AuthUsecaseImpl{repo}
}
