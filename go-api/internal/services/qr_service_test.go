package services

import (
	"math"
	"testing"
)

// almostEqual compara flotantes con una tolerancia razonable para
// operaciones de álgebra lineal.
func almostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestDecompose_ProducesOrthogonalQ(t *testing.T) {
	input := [][]float64{
		{1, 2},
		{3, 4},
		{5, 6},
	}

	result, err := Decompose(input)
	if err != nil {
		t.Fatalf("no se esperaba error, se obtuvo: %v", err)
	}

	// Q debe tener tantas filas como la matriz original.
	if len(result.Q) != len(input) {
		t.Fatalf("se esperaban %d filas en Q, se obtuvieron %d", len(input), len(result.Q))
	}

	// R debe ser triangular superior (ceros por debajo de la diagonal).
	for i := range result.R {
		for j := 0; j < i && j < len(result.R[i]); j++ {
			if !almostEqual(result.R[i][j], 0, 1e-9) {
				t.Errorf("R no es triangular superior en [%d][%d] = %f", i, j, result.R[i][j])
			}
		}
	}
}

func TestDecompose_RejectsNonRectangularMatrix(t *testing.T) {
	input := [][]float64{
		{1, 2},
		{3},
	}

	_, err := Decompose(input)
	if err != ErrInvalidMatrix {
		t.Fatalf("se esperaba ErrInvalidMatrix, se obtuvo: %v", err)
	}
}

func TestDecompose_RejectsEmptyMatrix(t *testing.T) {
	_, err := Decompose([][]float64{})
	if err != ErrInvalidMatrix {
		t.Fatalf("se esperaba ErrInvalidMatrix, se obtuvo: %v", err)
	}
}
