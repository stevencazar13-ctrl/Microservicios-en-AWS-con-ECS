# Arquitectura de Microservicios Desplegada en AWS (ECS Fargate + RDS + ECR)

Proyecto práctico de gestión en la nube que implementa una arquitectura de cuatro microservicios independientes desarrollados en distintos lenguajes de programación (**Python, Java, Go y Node.js**), contenedorizados con Docker y desplegados de forma serverless en **Amazon ECS con AWS Fargate**, utilizando **Amazon RDS (PostgreSQL)** para persistencia aislada por servicio y **Amazon CloudWatch** para monitoreo centralizado.

---

## Arquitectura del Sistema

* **Orquestación y Cómputo:** Amazon ECS con AWS Fargate (`microservicios-cluster`) ejecutando cuatro servicios independientes con tareas de auto-recuperación (`Desired tasks = 1`).
* **Registro de Contenedores:** Amazon ECR (`users-api`, `auth-api`, `orders-api`, `products-api`).
* **Persistencia:** Instancia única de Amazon RDS PostgreSQL (`microservicios-rds`) dividida en cuatro bases de datos lógicas independientes (`users_db`, `auth_db`, `orders_db`, `products_db`) bajo el patrón *Database-per-Service*.
* **Seguridad de Red:** Security Groups dedicados para controlar el tráfico entrante hacia los puertos `8000–8003` en Fargate (`ecs-microservicios-sg`) y el puerto `5432` en PostgreSQL.
* **Observabilidad:** Logs de contenedores centralizados en Amazon CloudWatch Logs (`/ecs/*`).

| Microservicio | Tecnología | Puerto | Base de Datos (RDS) | Endpoints Principales |
| :--- | :--- | :---: | :--- | :--- |
| **`users-api`** | Python (FastAPI / Uvicorn) | `8000` | `users_db` | `GET /health`, `POST /users`, `GET /users` |
| **`auth-api`** | Java (Spring Boot) | `8001` | `auth_db` | `GET /health`, `POST /register`, `POST /login`, `GET /logs` |
| **`orders-api`** | Go | `8002` | `orders_db` | `GET /health`, `POST /orders`, `GET /orders` |
| **`products-api`** | Node.js (JavaScript) | `8003` | `products_db` | `GET /health`, `POST /products`, `GET /products` |

---

## Estructura del Proyecto

```text
microservicios/
├── users-api/          # Servicio de gestión de usuarios (Python)
├── auth-api/           # Servicio de autenticación y auditoría (Java)
├── orders-api/         # Servicio de gestión de órdenes (Go)
├── products-api/       # Servicio de catálogo de productos (Node.js)
├── docker-compose.yml  # Orquestación local para desarrollo y pruebas
└── README.md
