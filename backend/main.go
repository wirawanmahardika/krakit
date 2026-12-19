package main

import (
	"krakit-backend/config"
	"krakit-backend/controller"
	"krakit-backend/db"
	"krakit-backend/middleware"
	"krakit-backend/service"
	"krakit-backend/storage"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	db := db.GetConnection()
	app := fiber.New(config.FiberConfig)
	storage := storage.NewBlobStorage()

	authService := service.NewAuthService(db)
	userService := service.NewUserService(db)
	stepService := service.NewStepService(db)
	tutorialService := service.NewTutorialService(storage, db)
	tutorialTambahanService := service.NewTutorialTambahanService(db)

	authController := controller.NewAuthController(authService)
	userController := controller.NewUserController(userService)
	stepController := controller.NewStepController(stepService)
	tutorialController := controller.NewTutorialController(tutorialService)
	tutorialTambahanController := controller.NewTutorialTambahanController(tutorialTambahanService)

	app.Use(cors.New(config.CorsConfig))

	// public route
	app.Post("/login", authController.Login)

	// authenticated routes are below this middleware
	app.Use(middleware.JwtAuth)
	app.Get("/steps", stepController.GetMany)
	app.Get("/step/:id", stepController.GetOne)
	app.Get("/tutorials", tutorialController.GetMany)
	app.Get("/tutorial/:id", tutorialController.GetOne)
	app.Get("/tutorial/:id_tutorial/tutorial-tambahans", tutorialTambahanController.GetMany)

	// admin routes are below this middleware
	app.Use(middleware.AuthAdmin)
	app.Post("/admin/user", userController.CreateUser)
	app.Post("/admin/step", stepController.CreateOne)
	app.Post("/admin/tutorial", tutorialController.CreateOne)
	app.Post("/admin/tutorial-tambahan", tutorialTambahanController.CreateOne)

	app.Get("/admin/users", userController.GetMany)
	app.Get("/admin/user/:id", userController.GetOne)
	app.Get("/admin/steps", stepController.AdminGetMany)
	app.Get("/admin/tutorials", tutorialController.AdminGetMany)
	app.Get("/admin/tutorial-tambahans", tutorialTambahanController.AdminGetMany)
	app.Get("/admin/tutorial-tambahan/:id", tutorialTambahanController.AdminGetOne)

	app.Delete("/admin/user/:id", userController.Delete)
	app.Delete("/admin/step/:id_step", stepController.Delete)
	app.Delete("/admin/tutorial/:id_tutorial", tutorialController.Delete)
	app.Delete("/admin/tutorial-tambahan/:id", tutorialTambahanController.Delete)

	app.Patch("/admin/user/update/:id", userController.Update)
	app.Patch("/admin/step/update/:id", stepController.Update)
	app.Patch("/admin/tutorial/update/:id", tutorialController.Update)
	app.Patch("/admin/tutorial-tambahan/update/:id", tutorialTambahanController.Update)

	app.Listen("localhost:3000")
}
