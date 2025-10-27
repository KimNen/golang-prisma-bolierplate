package ports

import "github.com/gofiber/fiber/v2"

type HTTPHandler interface {
    RegisterRoutes(app *fiber.App)
}
