package handlers

import "github.com/gofiber/fiber/v3"

func (h *Handler) InitRoutes(app *fiber.App) {
	api := app.Group("/api")

	api.Get("transactions", h.GetLast)
	api.Get("wallet/:id/balance", h.GetBalance)
	api.Post("/send", h.Send)
}
