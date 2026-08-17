package services

import (
	"errors"

	"gonum.org/v1/gonum/mat"

	"go-api/internal/models"
)

// ErrInvalidMatrix se devuelve cuando la matriz de entrada no es rectangular
// o vacio.
var ErrInvalidMatrix = errors.New("la matriz debe ser rectangular y contener al menos una fila y una columna")

// Decompose calcula la factorizacion QR de la matriz de entrada y devuelve
// las matrices Q (ortogonal) y R (triangular superior).
func Decompose(input [][]float64) (models.QRResult, error) {
	rows := len(input)
	if rows == 0 {
		return models.QRResult{}, ErrInvalidMatrix
	}
	cols := len(input[0])
	if cols == 0 {
		return models.QRResult{}, ErrInvalidMatrix
	}

	flat := make([]float64, 0, rows*cols)
	for _, row := range input {
		if len(row) != cols {
			return models.QRResult{}, ErrInvalidMatrix
		}
		flat = append(flat, row...)
	}

	a := mat.NewDense(rows, cols, flat)

	var qr mat.QR
	qr.Factorize(a)

	var q mat.Dense
	qr.QTo(&q)

	var r mat.Dense
	qr.RTo(&r)

	return models.QRResult{
		Q: denseToSlice(&q),
		R: denseToSlice(&r),
	}, nil
}

func denseToSlice(m *mat.Dense) [][]float64 {
	r, c := m.Dims()
	out := make([][]float64, r)
	for i := 0; i < r; i++ {
		out[i] = make([]float64, c)
		for j := 0; j < c; j++ {
			out[i][j] = m.At(i, j)
		}
	}
	return out
}
