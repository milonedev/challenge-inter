const { computeStats, isDiagonalMatrix } = require('../src/services/statsService');

describe('statsService', () => {
  test('max, min, promedio y suma correctamente', () => {
    const result = computeStats({ name: 'R', data: [[2, 0], [0, 4]] });
    expect(result.max).toBe(4);
    expect(result.min).toBe(0);
    expect(result.sum).toBe(6);
    expect(result.average).toBe(1.5);
    expect(result.name).toBe('R');
  });

  test('detecta una matriz diagonal', () => {
    expect(isDiagonalMatrix([[5, 0], [0, 3]])).toBe(true);
  });

  test('detecta una matriz no diagonal', () => {
    expect(isDiagonalMatrix([[5, 1], [0, 3]])).toBe(false);
  });

  test('detecta una matriz diagonal rectangular (fuera de diagonal en cero)', () => {
    expect(isDiagonalMatrix([[7, 0, 0], [0, 2, 0]])).toBe(true);
  });
});
