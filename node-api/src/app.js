const express = require("express");
const path = require("path");
const OpenApiValidator = require("express-openapi-validator");

const routes = require("./routes/statsRoutes");
const errorHandler = require("./middlewares/errorHandler");

function createApp() {
  const app = express();
  app.use(express.json());

  const apiSpec = path.join(__dirname, "..", "contract", "openapi.yaml");

  app.use(
    "/api/v1",
    OpenApiValidator.middleware({
      apiSpec,
      validateRequests: true,
      validateResponses: true,
    }),
  );

  app.use("/api/v1", routes);

  app.use(errorHandler);

  return app;
}

module.exports = createApp;
