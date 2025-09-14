package routes

import (
	"gofiber-mongo-app/src/middleware"
	"gofiber-mongo-app/src/module/auth"
	"gofiber-mongo-app/src/module/health"
	"gofiber-mongo-app/src/module/user"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	api := app.Group("/api")
	v1 := api.Group("/v1")

	// Health check
	healthController := health.NewHealthController()
	v1.Get("/health", healthController.HealthCheck)

	// Auth routes (public)
	authController := auth.NewAuthController()
	authRoutes := v1.Group("/auth")
	authRoutes.Post("/register", authController.Register)
	authRoutes.Post("/login", authController.Login)

	// Protected routes
	protected := v1.Use(middleware.JWTMiddleware())

	// Auth protected routes
	protected.Get("/auth/profile", authController.GetProfile)

	// User routes (protected)
	userController := user.NewUserController()
	userRoutes := protected.Group("/users")
	userRoutes.Get("/", userController.GetAllUsers)
	userRoutes.Get("/:id", userController.GetUser)
	userRoutes.Put("/:id", userController.UpdateUser)
	userRoutes.Delete("/:id", userController.DeleteUser)
}
