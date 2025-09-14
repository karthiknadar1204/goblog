package main

// go get github.com/gofiber/fiber/v2
import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/karthiknadar1204/blog/database"
	"github.com/karthiknadar1204/blog/router"
)

func main() {

	database.ConnectDB()

	postgres, err := database.DBConn.DB()

	if err != nil {
		panic("Failed to connect to database")
	}

	defer postgres.Close()

	app := fiber.New()

	app.Static("/static", "./static")

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept",
	}))

	app.Use(logger.New())

	router.SetupRoutes(app)

	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"message": "Hello, World!"})
		// return c.SendString("Hello, World!")
	})

	app.Listen(":8000")

}
