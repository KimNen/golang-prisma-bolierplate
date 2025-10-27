package httpadapter

import (
    "github.com/gofiber/fiber/v2"
    "myapp/internal/application"
    "myapp/internal/domain"
)

type FiberHandler struct {
    svc *application.ClaimService
}

func NewFiberHandler(svc *application.ClaimService) *FiberHandler {
    return &FiberHandler{svc: svc}
}

func (h *FiberHandler) RegisterRoutes(app *fiber.App) {
    app.Get("/claims/:id", h.getClaim)
    app.Post("/claims", h.createClaim)
    app.Post("/claims/:id/approve", h.approveClaim)
}

func (h *FiberHandler) getClaim(c *fiber.Ctx) error {
    claim, err := h.svc.Get(c.Context(), c.Params("id"))
    if err != nil {
        return c.Status(404).JSON(fiber.Map{"error": err.Error()})
    }
    return c.JSON(claim)
}

type createDTO struct {
    Title  string `json:"title"`
    Amount int64  `json:"amount"`
}

func (h *FiberHandler) createClaim(c *fiber.Ctx) error {
    var dto createDTO
    if err := c.BodyParser(&dto); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": err.Error()})
    }
    cl, err := h.svc.Create(c.Context(), &domain.Claim{
        Title:  dto.Title,
        Amount: dto.Amount,
        Status: "PENDING",
    })
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": err.Error()})
    }
    return c.Status(201).JSON(cl)
}

func (h *FiberHandler) approveClaim(c *fiber.Ctx) error {
    cl, err := h.svc.Approve(c.Context(), c.Params("id"))
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": err.Error()})
    }
    return c.JSON(cl)
}
