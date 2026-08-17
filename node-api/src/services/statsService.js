/**
 * Calcula estadísticas (max, min, avg )
 * para una matriz nombrada.
 *
 * @param {{name: string, data: number[][]}} namedMatrix
 * @returns {{name: string, max: number, min: number, average: number, sum: number, isDiagonal: boolean}}
 */
function computeStats(namedMatrix) {
  const { name, data } = namedMatrix;

  let max = -Infinity;
  let min = Infinity;
  let sum = 0;
  let count = 0;

  for (const row of data) {
    for (const value of row) {
      if (value > max) max = value;
      if (value < min) min = value;
      sum += value;
      count += 1;
    }
  }

  const average = count > 0 ? sum / count : 0;

  return {
    name,
    max,
    min,
    average,
    sum,
    isDiagonal: isDiagonalMatrix(data),
  };
}

/**
 * Determina si una matriz es diagonal: todo elemento fuera de la
 * diagonal principal (i !== j) debe ser 0
 *
 * @param {number[][]} data
 * @returns {boolean}
 */
function isDiagonalMatrix(data) {
  for (let i = 0; i < data.length; i++) {
    const row = data[i];
    for (let j = 0; j < row.length; j++) {
      if (i !== j && row[j] !== 0) {
        return false;
      }
    }
  }
  return true;
}

/**
 * Calcula estadisticas para una lista de matrices nombradas.
 *
 * @param {{name: string, data: number[][]}[]} matrices
 */
function computeAllStats(matrices) {
  return matrices.map(computeStats);
}

module.exports = { computeStats, isDiagonalMatrix, computeAllStats };
