package usecase

import "github.com/seccret404/Absensi-BE-with-Golang/internal/domain"

type AuthUsecase interface{
	Register(user *domain.User)error
	Login(email, password string)(*domain.User, error)
}