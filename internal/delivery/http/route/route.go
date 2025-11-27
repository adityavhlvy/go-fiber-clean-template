package route

import (
	"github.com/adityavhlvy/go-fiber-clean-template/internal/delivery/http/controller"
	"github.com/gofiber/fiber/v3"
)

func SetupRoutes(app *fiber.App, userController *controller.UserController) {
	api := app.Group("/api")
	v1 := api.Group("/v1")

	users := v1.Group("/users")
	users.Post("/", userController.Create)
	users.Get("/", userController.FindAll)
	users.Get("/:id", userController.FindByID)
	users.Patch("/:id", userController.Update)
	users.Delete("/:id", userController.SoftKill)
	users.Delete("/:id/hard", userController.HardKill)
	users.Patch("/:id/restore", userController.Restore)
}
