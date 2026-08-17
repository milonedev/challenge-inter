package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"go-api/internal/models"
)

// NodeClient es un cliente HTTP para comunicarse con la API de estadisticas
// en Node.js.
type NodeClient struct {
	baseURL string
	http    *http.Client
}

// NewNodeClient crea un NodeClient apuntando a baseURL.
func NewNodeClient(baseURL string) *NodeClient {
	return &NodeClient{
		baseURL: baseURL,
		http:    &http.Client{Timeout: 5 * time.Second},
	}
}

// FetchStats envia las matrices a la API de Node.js y devuelve las
// estadisticas calculadas.
func (c *NodeClient) FetchStats(req models.StatsRequest) ([]models.MatrixStats, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("no se pudo serializar la solicitud: %w", err)
	}

	httpReq, err := http.NewRequest(http.MethodPost, c.baseURL+"/api/v1/matrices/stats", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("error al contactar la API de estadisticas: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("la API de estadísticas respondio %d: %s", resp.StatusCode, string(respBody))
	}

	var statsResp models.StatsResponse
	if err := json.Unmarshal(respBody, &statsResp); err != nil {
		return nil, fmt.Errorf("no se pudo interpretar la respuesta de estadisticas: %w", err)
	}

	return statsResp.Matrices, nil
}
