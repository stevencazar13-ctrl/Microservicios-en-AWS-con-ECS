# Arquitectura de 4 Microservicios con Docker y SQLite

Arquitectura políglota de 4 microservicios independientes, cada uno con su propia base de datos SQLite persistida en un volumen nombrado de Docker, lista para despliegue en AWS (EC2 / ECR / ECS).

## Servicios y Puertos

| Servicio | Stack | Puerto | Base de Datos | Volumen Docker |
| :--- | :--- | :---: | :--- | :--- |
| `users-api` | Python 3.12 + FastAPI | `8000` | `/data/users.db` | `users_data` |
| `auth-api` | Java 17 + Spring Boot | `8001` | `/data/auth.db` | `auth_data` |
| `orders-api` | Go 1.23 + `modernc.org/sqlite` | `8002` | `/data/orders.db` | `orders_data` |
| `products-api` | Node.js 22 + Express + `node:sqlite` | `8003` | `/data/products.db` | `products_data` |

## Ejecución con Docker Compose

```bash
# Construir imágenes y levantar los 4 servicios en segundo plano
docker compose up -d --build

# Ver estado de los contenedores
docker compose ps

# Detener y eliminar contenedores (mantiene los volúmenes y datos)
docker compose down

# Detener y eliminar contenedores + volúmenes (reinicio limpio de BDs)
docker compose down -v