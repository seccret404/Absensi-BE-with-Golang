package domain

import "gorm.io/gorm"

type Attendance struct{
	gorm.Model
	Status	string	`json:"status"`
	Location	string	`json:"location"`
	CheckIn		string	`json:"check_in"`
	CheckOut	string	`json:"check_out"`
	UserID		int		`json:"user_id"`
}