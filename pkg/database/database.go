package database

import (
	"fmt"
	"log"
	"os"

	"github.com/seccret404/Absensi-BE-with-Golang/internal/domain"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB
func ConnectDB()(*gorm.DB, error){
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASS"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	db, err:= gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil{
		return nil, fmt.Errorf("failed connect to db: %w", err)
	}

	log.Println("Connect to database")

	//automigrate
	if err:= db.AutoMigrate(
		&domain.User{},
		&domain.Attendance{},
		
	);
	err != nil{
		return nil, fmt.Errorf("automigrate filed: %w", err)
	}
	log.Println("Success automigrate")

	DB = db

	return db, nil
}