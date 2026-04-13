package routes

import (
	"backend-wisata/handlers"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App, destinasiHandler *handlers.DestinasiHandler) {
	api := app.Group("/api")

	api.Get("/destinasi", destinasiHandler.GetAllDestinasi)
	api.Get("/destinasi/:id", destinasiHandler.GetDestinasiDetail)
	api.Post("/destinasi/:id/ulasan", destinasiHandler.CreateUlasan)
	api.Get("/terdekat", destinasiHandler.GetNearestDestinasi)
}
