package handlers

import (
	"github.com/gofiber/fiber/v2"

	"go-api/internal/models"
	"go-api/internal/services"
)

// QRHandler agrupa las dependencias necesarias para procesar solicitudes
// de descomposición QR.
type QRHandler struct {
	NodeClient *services.NodeClient
}

// NewQRHandler crea un QRHandler.
func NewQRHandler(nodeClient *services.NodeClient) *QRHandler {
	return &QRHandler{NodeClient: nodeClient}
}

// Process godoc
// @Summary      Descompone una matriz en QR y obtiene estadisticas
// @Description  Recibe una matriz rectangular calcula su factorizacion QR (Q y R) y envia ambas matrices a la API de estadisticas en Node.js, devolviendo el resultado combinado.
// @Tags         matrix
// @Accept       json
// @Produce      json
// @Param        request body models.MatrixRequest true "Matriz de entrada"
// @Success      200 {object} models.ProcessResponse
// @Success      200 {object} models.ErrorResponse
// @Router       /api/v1/matrix/qr [post]
func (h *QRHandler) Process(c *fiber.Ctx) error {
	var req models.MatrixRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "cuerpo de la solicitud invalida se esperaba {\"matrix\": [[...]]}",
		})
	}

	qrResult, err := services.Decompose(req.Matrix)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	statsReq := models.StatsRequest{
		Matrices: []models.NamedMatrix{
			{Name: "Q", Data: qrResult.Q},
			{Name: "R", Data: qrResult.R},
		},
	}

	stats, err := h.NodeClient.FetchStats(statsReq)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(models.ProcessResponse{
		Original: req.Matrix,
		QR:       qrResult,
		Stats:    stats,
	})
}

// Health godoc
// @Summary      Estado del servicio
// @Tags         health
// @Produce      json
// @Success      200 {object} models.ErrorResponse
// @Router       /health [get]
func Health(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "ok"})
}
