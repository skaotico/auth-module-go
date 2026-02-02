# Overview - Auth API

## Descripción general

`auth-api` es un microservicio de autenticación desarrollado en **Go** que se encarga de gestionar el login de usuarios y la emisión de **JWT (JSON Web Tokens)** para autenticación en otros servicios.  

Proporciona endpoints para:

- Autenticación de usuarios mediante email/username y contraseña.
- Generación de **JWT** y **refresh tokens**.
- Validación y renovación de tokens.

El microservicio está diseñado siguiendo **arquitectura limpia (Clean Architecture)** y **DDD (Domain-Driven Design)**, separando claramente las capas de dominio, aplicación e infraestructura.

---

## Tecnologías

- **Lenguaje:** Go
- **Base de datos:** PostgreSQL
- **Cache / tokens:** Redis (opcional para blacklist o refresh tokens)
- **Autenticación:** JWT
- **Gestión de contraseñas:** Bcrypt / Argon2
- **Contenedores:** Docker / Docker Compose

---

## Flujo de autenticación

1. El usuario envía sus credenciales (`email/username + password`) al endpoint de login.
2. La API verifica las credenciales contra la base de datos **PostgreSQL**.
3. Si las credenciales son válidas:
   - Se genera un **JWT** con información mínima de usuario.
   - Se genera un **refresh token** (opcionalmente almacenado en Redis).
4. La API retorna ambos tokens al cliente.
5. El cliente utiliza el JWT para acceder a otros servicios protegidos.
6. Cuando el JWT expira, el cliente puede usar el **refresh token** para obtener un nuevo JWT.

---

## Endpoints principales

| Endpoint              | Método | Descripción                        |
|-----------------------|--------|------------------------------------|
| `/login`              | POST   | Autentica al usuario y retorna JWT + refresh token |
| `/refresh`            | POST   | Genera un nuevo JWT usando refresh token |
| `/logout`             | POST   | Invalida el refresh token (opcional) |

---

## Seguridad

- Las contraseñas se almacenan **hashadas** (Bcrypt o Argon2).
- Los **JWT** tienen fecha de expiración corta.
- Los **refresh tokens** pueden ser revocados y almacenados en Redis para mayor control.
- Todos los endpoints usan **HTTPS** en producción.

---

## Arquitectura

