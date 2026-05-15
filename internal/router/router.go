package router

import (
	"api-go-fiber/internal/handler"

	"github.com/gofiber/fiber/v3"
)

// Setup registers all application routes on the Fiber app.
func Setup(app *fiber.App, userHandler *handler.UserHandler) {
	// Health check
	app.Get("/api/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"success": true,
			"message": "Server is running 🚀",
		})
	})

	// API v1 routes
	v1 := app.Group("/api/v1")

	// User routes
	users := v1.Group("/users")
	users.Post("/", userHandler.Create)
	users.Get("/", userHandler.GetAll)
	users.Get("/:id", userHandler.GetByID)
	users.Put("/:id", userHandler.Update)
	users.Delete("/:id", userHandler.Delete)
}
