# Matrix Stats API (Node.js + Express)

API RESTful, desarrollada con un enfoque **contract-first**, que recibe un
conjunto de matrices (por ejemplo, Q y R enviadas por la API en Go despues
de una factorizacion QR) y devuelve, para cada una: valor maximo, valor
minimo, promedio, suma total y si es una matriz diagonal.

## Arquitectura

Ver diagrama completo en el README de la API en Go. En resumen: esta API
es consumida internamente por la API en Go (`POST /api/v1/matrices/stats`)
y devuelve las estadisticas que la API en Go le reenvia al cliente final.

## Enfoque contract-first

El contrato (`contract/openapi.yaml`) se define **primero**, como fuente
de verdad, y despues se implementa el codigo para satisfacerlo. En
runtime, [`express-openapi-validator`](https://github.com/cdimascio/express-openapi-validator)
carga ese mismo YAML y valida automaticamente cada request y response
contra los esquemas declarados — si el body no cumple el contrato (por
ejemplo, falta `matrices`, una fila no es un array de numeros, etc), la
peticion se rechaza con `400` antes de llegar al controlador. Esto es lo
opuesto al enfoque code-first que se usa en la API en Go.

## Stack

- Node.js 20 + Express 4
- `express-openapi-validator` (validacion contra el contrato OpenAPI)
- Jest (pruebas unitarias)
- Docker

## Estructura del proyecto

```
node-api/
├── contract/
│   └── openapi.yaml          # Contrato OpenAPI (fuente de verdad, contract-first)
├── src/
│   ├── app.js                 # Configuracion de Express + validador OpenAPI
│   ├── server.js              # Punto de entrada (listen)
│   ├── routes/statsRoutes.js
│   ├── controllers/statsController.js
│   ├── services/statsService.js   # Logica de calculo de estadisticas
│   └── middlewares/errorHandler.js
├── test/statsService.test.js
├── Dockerfile
├── .dockerignore
├── .env.example
└── package.json
```

## Ejecutar localmente (sin Docker)

```bash
npm install
npm start
```

Variables de entorno (revisar `.env.example`):

| Variable | Descripcion                          | Default |
|----------|----------------------------------------|---------|
| `PORT`   | Puerto de escucha de esta API          | `3000`  |

## Ejecutar con Docker

```bash
docker build -t matrix-stats-api .
docker run --rm -p 3000:3000 matrix-stats-api
```

### Ejecutar junto con la API en Go (red compartida)

```bash
docker network create matrix-net

docker run -d --name node-api --network matrix-net -p 3000:3000 matrix-stats-api

docker run -d --name go-api --network matrix-net -p 8080:8080 \
  -e NODE_API_URL=http://node-api:3000 matrix-qr-api
```

## Endpoints

### `POST /api/v1/matrices/stats`

**Request**

```json
{
  "matrices": [
    { "name": "Q", "data": [[0.6, 0.8], [-0.8, 0.6]] },
    { "name": "R", "data": [[5, 0], [0, 3]] }
  ]
}
```

**Response `200 OK`**

```json
{
  "matrices": [
    { "name": "Q", "max": 0.8, "min": -0.8, "average": 0.3, "sum": 1.2, "isDiagonal": false },
    { "name": "R", "max": 5,   "min": 0,    "average": 2,   "sum": 8,   "isDiagonal": true }
  ]
}
```

**Response `400 Bad Request`** (por ejemplo, `matrices` vacio o ausente)

```json
{
  "message": "request/body/matrices must NOT have fewer than 1 items",
  "errors": [
    { "path": ".body.matrices", "message": "must NOT have fewer than 1 items" }
  ]
}
```

### `GET /api/v1/health`

Devuelve `{"status": "ok"}` para los health checks.

## Ejemplo con `curl`

```bash
curl -X POST http://localhost:3000/api/v1/matrices/stats \
  -H "Content-Type: application/json" \
  -d '{"matrices":[{"name":"Q","data":[[0.6,0.8],[-0.8,0.6]]},{"name":"R","data":[[5,0],[0,3]]}]}'
```

## Pruebas

```bash
npm test
```

## Decisiones tecnicas y supuestos

- **Diagonalidad por matriz**: como la API en Go envia Q y R por
  separado (cada una como `NamedMatrix`), la diagonalidad se calcula
  individualmente por matriz (`isDiagonal`), lo que permite distinguir
  cual de las dos, si alguna, es diagonal — mas informativo que una
  unica bandera global sobre "alguna matriz".
- **Matrices no cuadradas**: `isDiagonalMatrix` generaliza la definicion
  a matrices rectangulares (todo elemento fuera de la posicion `i === j`
  tiene que ser `0`), en vez de asumir siempre matrices cuadradas.
- **Validacion de negocio delegada al contrato**: la forma, tipos y
  cardinalidad minima (`minItems`) se validan via OpenAPI; el servicio de
  estadisticas asume datos ya validos, manteniendo la logica de negocio
  simple y testeable de forma aislada.
- **JWT**: no se implemento (era el punto opcional del reto); queda
  documentado como mejora futura evidente, por ejemplo agregando
  `express-jwt` y compartiendo el secreto/clave publica con la API en Go.
