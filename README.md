# Levantar el proyecto completo con Docker

Este proyecto tiene dos servicios que se levantan juntos con un solo comando usando Docker Compose:

- go-api — API en Go (Fiber), puerto 8080
- node-api — API en Node.js (Express), puerto 3000

## Requisitos previos

- Docker instalado y corriendo
- Docker Compose (viene incluido con Docker Desktop)

## Estructura esperada

proyecto/
├── go-api/
│ └── Dockerfile
├── node-api/
│ └── Dockerfile
└── docker-compose.yml

Las dos carpetas (go-api/ y node-api/) tienen que estar al mismo nivel que el docker-compose.yml, osea en la raiz del proyecto.

## 1. Clonar los repos (si aun no los tenes)

## 2. Ubicarte en la raiz del proyecto

cd proyecto/

Verifica que el docker-compose.yml este ahi, junto a las dos carpetas.

## 3. Levantar todo con un solo comando

docker-compose up --build

Este comando:

- Construye la imagen de go-api (usando su Dockerfile)
- Construye la imagen de node-api (usando su Dockerfile)
- Levanta node-api primero (puerto 3000)
- Levanta go-api despues (puerto 8080), conectado a node-api mediante la variable NODE_API_URL=http://node-api:3000
- Conecta ambos servicios en la misma red interna de Docker (matrix-net)

El flag --build forza a reconstruir las imagenes. Usalo siempre que cambies codigo o dependencias. Si no hiciste cambios, podes correr solo docker-compose up.

## 4. Verificar que todo esta funcionando

- Go API - health check: http://127.0.0.1:8080/health
- Go API - Swagger: http://127.0.0.1:8080/swagger/index.html
- Node API - health check: http://127.0.0.1:3000/api/v1/health

## 5. Correr en segundo plano (opcional)

Si no queres que los logs te ocupen toda la terminal:

docker-compose up --build -d

Para ver los logs despues:

docker-compose logs -f

## 6. Bajar los contenedores

docker-compose down

Si tambien queres borrar las imagenes que se construyeron:

docker-compose down --rmi local

## Comandos utiles

| Comando                         | Que hace                                    |
| ------------------------------- | ------------------------------------------- |
| docker-compose up --build       | Construye y levanta ambos servicios         |
| docker-compose up --build -d    | Igual, pero en segundo plano                |
| docker-compose down             | Detiene y elimina los contenedores          |
| docker-compose logs -f          | Muestra los logs en vivo de ambos servicios |
| docker-compose ps               | Lista el estado de los contenedores         |
| docker-compose restart go-api   | Reinicia solo la API en Go                  |
| docker-compose restart node-api | Reinicia solo la API en Node                |
