package router

import (
	"github.com/gofiber/fiber/v2"
	"github.com/karthiknadar1204/blog/controller"
)

func SetupRoutes(app *fiber.App) {
	app.Get("/", controller.Bloglist)
	// app.Get("/:id", controller.BlogDetail)
	app.Post("/", controller.BlogCreate)
	app.Put("/:id", controller.BlogUpdate)
	app.Delete("/:id", controller.BlogDelete)
}
