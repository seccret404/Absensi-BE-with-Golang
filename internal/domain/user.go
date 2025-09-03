package domain

import "gorm.io/gorm"

type User struct{
	gorm.Model
	Name	string	`json:"name"`
	Email	string	`json:"email" gorm:"unique; not null"`
	Password	string	`json:"password" gorm:"not null"`
	NoTelp	int64	`json:"no_telp" gorm:"not null"`
	Role 	string	`json:"role"`
	Division	string	`json:"division"`
	Attendances	[]Attendance `gorm:"foreignKey:UserID"`

}