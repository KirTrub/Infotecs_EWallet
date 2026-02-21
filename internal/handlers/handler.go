package handlers

import (
	"strconv"

	"github.com/KirTrub/Infotecs_EWallet/internal/apperrors"
	"github.com/KirTrub/Infotecs_EWallet/internal/models"
	"github.com/KirTrub/Infotecs_EWallet/internal/services"
	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service *services.Service
}

func NewHandler(service *services.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetLast(c fiber.Ctx) error {
	ctx := c.Context()
	count, err := strconv.Atoi(c.Query("count"))
	if err != nil {
		return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{"error": "Invalid request"})
	}

	transactions, err := h.service.Transaction.GetLast(ctx, count)

	if err != nil {
		return c.Status(fiber.ErrInternalServerError.Code).JSON(fiber.Map{"error": "Internal error"})
	}

	return c.JSON(transactions)
}

func (h *Handler) GetBalance(c fiber.Ctx) error {
	ctx := c.Context()
	id := c.Params("id")

	wallet, err := h.service.Wallet.GetWallet(ctx, id)
	if err != nil {
		switch err {
		case apperrors.ErrWalletNotFound:
			return c.Status(fiber.ErrNotFound.Code).JSON(fiber.Map{"error": "Wallet not found"})
		default:
			return c.Status(fiber.ErrInternalServerError.Code).JSON(fiber.Map{"error": "Internal error"})

		}
	}

	return c.JSON(wallet)
}

func (h *Handler) Send(c fiber.Ctx) error {
	ctx := c.Context()
	var transaction models.Transaction

	if err := c.Bind().Body(&transaction); err != nil {
		return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{"error": "Invalid body"})
	}

	err := h.service.Transaction.Send(ctx, transaction)

	if err != nil {
		switch err {
		case apperrors.ErrInsufficientFunds:
			return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{"error": "Insufficient funds"})
		case apperrors.ErrInvalidAmount:
			return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{"error": "Invalid amount"})
		case apperrors.ErrSameWallets:
			return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{"error": "Wallets are the same"})
		case apperrors.ErrWalletNotFound:
			return c.Status(fiber.ErrNotFound.Code).JSON(fiber.Map{"error": "Wallet not found"})
		default:
			return c.Status(fiber.ErrInternalServerError.Code).JSON(fiber.Map{"error": "Internal error"})

		}

	}

	return c.Status(fiber.StatusOK).SendString("")
}
