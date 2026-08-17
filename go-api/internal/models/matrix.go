package models

// MatrixRequest es el payload de entrada para la descomposicion QR.
type MatrixRequest struct {
	// Matrix es una matriz rectangular de números.
	Matrix [][]float64 `json:"matrix"`
}

// NamedMatrix representa una matriz identificada por un nombre.
type NamedMatrix struct {
	Name string      `json:"name" example:"Q"`
	Data [][]float64 `json:"data"`
}

// QRResult contiene las matrices Q (ortogonal) y R (triangular superior)
// resultantes de la factorización QR.
type QRResult struct {
	Q [][]float64 `json:"q"`
	R [][]float64 `json:"r"`
}

// StatsRequest es el payload enviado a la API de estadísticas en Node.js.
type StatsRequest struct {
	Matrices []NamedMatrix `json:"matrices"`
}

// MatrixStats contiene las estadísticas calculadas para una matriz.
type MatrixStats struct {
	Name       string  `json:"name"`
	Max        float64 `json:"max"`
	Min        float64 `json:"min"`
	Average    float64 `json:"average"`
	Sum        float64 `json:"sum"`
	IsDiagonal bool    `json:"isDiagonal"`
}

// StatsResponse es la respuesta devuelta por la API de estadísticas en Node.js.
type StatsResponse struct {
	Matrices []MatrixStats `json:"matrices"`
}

// ProcessResponse es la respuesta final combinada devuelta al cliente.
type ProcessResponse struct {
	Original [][]float64   `json:"original"`
	QR       QRResult      `json:"qr"`
	Stats    []MatrixStats `json:"stats"`
}
