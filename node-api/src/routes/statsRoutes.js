const { Router } = require('express');
const { postMatrixStats, getHealth } = require('../controllers/statsController');

const router = Router();

router.post('/matrices/stats', postMatrixStats);
router.get('/health', getHealth);

module.exports = router;
