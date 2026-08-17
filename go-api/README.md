# go-api

API en Go (Fiber) para descomposicion QR de matrices, con envio de estadisticas a una API complementaria en Node.js.

## Requisitos previos

- [Go](https://go.dev/dl/) 1.21+
- [CompileDaemon](https://github.com/githubnemo/CompileDaemon) (para recarga automatica en desarrollo)
- [swag](https://github.com/swaggo/swag) (para generar la documentacion Swagger)
- La API de estadisticas en Node.js corriendo (o accesible) en la url configurada

## 1. Clonar el repo

```bash
git clone https://github.com/milonedev/challenge-17082026
cd go-api
```

## 2. Instalar dependencias

```bash
go mod download
```

## 3. Instalar herramientas de desarrollo

```bash
go install github.com/githubnemo/CompileDaemon@latest
go install github.com/swaggo/swag/cmd/swag@latest
```

Asegurate de tener `$GOPATH/bin` en tu `PATH`, sino te va a tirar command not found:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

## 4. Configurar variables de entorno

Crea un archivo `.env` en la raiz del proyecto:

```bash
cp .env.example .env
```

Y define la url de la API de estadisticas en Node.js:

```env
NODE_API_URL=http://localhost:3000
```

> Ajusta el valor segun donde este corriendo tu API de Node (host y puerto), sino no te va a poder conectar.

## 5. Generar la documentacion Swagger

```bash
swag init -g cmd/api/main.go -o docs
```

Esto genera (o actualiza) la carpeta `docs/` con `docs.go`, `swagger.json` y `swagger.yaml`. Hay que correr este paso cada vez que cambies las anotaciones `@Summary`, `@Success`, `@Failure`, etc en los handlers, sino la doc queda desactualizada y no refleja los cambios.

## 6. Levantar el proyecto en desarrollo (con recarga automatica)

```bash
CompileDaemon -build="go build -o ./tmp/main ./cmd/api" -command="./tmp/main" -exclude-dir="tmp,docs,.git"
```

O si ya agregaste el target al `Makefile`:

```bash
make watch
```

## 7. Levantar el proyecto sin recarga automatica (para produccion o algo simple)

```bash
go build -o ./tmp/main ./cmd/api
./tmp/main
```

## 8. Verificar que todo este funcionando

- Health check: [http://127.0.0.1:8080/health](http://127.0.0.1:8080/health)
- Documentacion Swagger: [http://127.0.0.1:8080/swagger/index.html](http://127.0.0.1:8080/swagger/index.html)

## Estructura del proyecto

```
go-api/
├── cmd/
│   └── api/
│       └── main.go          # punto de entrada
├── internal/
│   ├── handlers/             # controladores HTTP (Fiber)
│   ├── models/                # structs de request/response
│   └── services/              # logica de negocio (QR, cliente Node.js)
├── docs/                      # generado por swag init
├── .env                        # variables de entorno (no versionar!!)
└── README.md
```

## Notas

- No subas el `.env` al repo, agregalo al `.gitignore` si no esta ya.
- Si tocas los modelos o las anotaciones de swagger, acordate de correr `swag init` (paso 5) antes de levantar el server, sino te va a quedar la doc vieja y desactualizada.