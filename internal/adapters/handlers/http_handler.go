package handlers

import (
	"database/sql"
	"digimon-backend/internal/core/ports"
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type HttpHandler struct {
	service ports.DigimonService
}

func NewHTTPHandler(service ports.DigimonService) *HttpHandler {
	return &HttpHandler{service: service}
}

var validLimits = map[int]bool{10: true, 15: true, 20: true, 50: true}

func (h *HttpHandler) GetAll(c *fiber.Ctx) error {
	page := c.QueryInt("page", 0)
	limit := c.QueryInt("limit", 10)

	if page < 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "page must be >= 0"})
	}
	if !validLimits[limit] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "limit must be 10, 15, 20 or 50"})
	}

	result, err := h.service.GetAll(page, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(result)
}

func (h *HttpHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}

	digimon, err := h.service.GetByID(id)
	if errors.Is(err, sql.ErrNoRows) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "not found"})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(digimon)
}

func (h *HttpHandler) GetByName(c *fiber.Ctx) error {
	name := c.Params("name")

	digimon, err := h.service.GetByName(name)
	if errors.Is(err, sql.ErrNoRows) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "not found"})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(digimon)
}
