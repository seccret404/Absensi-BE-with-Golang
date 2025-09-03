package repository

import "github.com/seccret404/Absensi-BE-with-Golang/internal/domain"

type AuthRepository interface{
	CreateUser(user *domain.User)error
	GetUserByEmail(email string)(*domain.User, error)
}
