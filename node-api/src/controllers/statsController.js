const { computeAllStats } = require('../services/statsService');

/**
 * POST /api/v1/matrices/stats
 * El body ya fue validado contra el contrato OpenAPI por el middleware
 * express-openapi-validator antes de llegar aquí.
 */
function postMatrixStats(req, res) {
  const { matrices } = req.body;
  const stats = computeAllStats(matrices);
  res.status(200).json({ matrices: stats });
}

/**
 * GET /api/v1/health
 */
function getHealth(req, res) {
  res.status(200).json({ status: 'ok' });
}

module.exports = { postMatrixStats, getHealth };
