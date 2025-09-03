package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/seccret404/Absensi-BE-with-Golang/internal/handler"
)

func RoutesApp(app *fiber.App,
		authHandler *handler.AuthHandler,
	){
	api := app.Group("/api")

	api.Post("/login", authHandler.Login)
	api.Post("/register", authHandler.Register)



	//for role setup
	// protected := api.Group("/admin")
	// protected.Use(middleware.JWTProtected(), middleware.RoleRequired("role(buyer/admin)"))
	// protected.Get("/dashboard", func(c *fiber.Ctx) error {
	// 	return c.SendString("Admin Dashboard!")
	// })
}