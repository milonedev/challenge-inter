# ---- Etapa de build ----
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Cachear dependencias primero
COPY go.mod go.sum ./
RUN go mod download

# Copiar el resto del código
COPY . .

# Compilar el binario (estático, sin CGO)
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/main ./cmd/api

# ---- Etapa final (imagen liviana) ----
FROM alpine:latest

WORKDIR /app

# Certificados TLS por si la API hace requests HTTPS salientes
RUN apk --no-cache add ca-certificates

COPY --from=builder /app/main .
COPY --from=builder /app/docs ./docs

EXPOSE 8080

CMD ["./main"]
