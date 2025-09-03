package main

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
	"github.com/seccret404/Absensi-BE-with-Golang/internal/handler"
	"github.com/seccret404/Absensi-BE-with-Golang/internal/repository"
	"github.com/seccret404/Absensi-BE-with-Golang/internal/routes"
	"github.com/seccret404/Absensi-BE-with-Golang/internal/usecase"
	"github.com/seccret404/Absensi-BE-with-Golang/pkg/database"
)


func main(){
	err := godotenv.Load()
	if err != nil{
		fmt.Println("gagal load .env : %w", err)
	}

	db, err:= database.ConnectDB()
	if err != nil{
		log.Fatal(err)
	}

	db.AutoMigrate()

	app:= fiber.New()

	//cors
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
	}))

	//auth
	authRepo := repository.NewAuthRepository()
	authUsecase := usecase.NewAuthUsecase(authRepo)
	authHandler := handler.NewAuthHandler(authUsecase)


	routes.RoutesApp(app, authHandler)


	app.Get("/", func (c *fiber.Ctx)error  {
		return c.SendString("Hello world!")
	})

	log.Fatal(app.Listen(":8000"))

}