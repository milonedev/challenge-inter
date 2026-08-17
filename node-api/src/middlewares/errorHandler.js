/**
 * Middleware central de manejo de errores, los
 * errores de validacion lanzados por express-openapi-validator al formato de
 * error definido en el contrato
 */
// eslint-disable-next-line no-unused-vars
function errorHandler(err, req, res, next) {
  const status = err.status || 500;
  res.status(status).json({
    message: err.message || 'Error interno del servidor',
    errors: err.errors || undefined,
  });
}

module.exports = errorHandler;
