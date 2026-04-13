# Overview - Auth API

## Descripción general

`auth-api` es un microservicio de autenticación de alta fidelidad desarrollado en **Go**. Implementa un flujo robusto de autenticación basado en **JWT** y **Refresh Token Rotation**.

El microservicio está diseñado siguiendo los principios de **Arquitectura Hexagonal**, **DDD (Domain-Driven Design)** y **Clean Architecture**, asegurando que el núcleo del negocio esté protegido de cambios externos.

---

## Arquitectura del Sistema

El sistema se organiza en capas concéntricas donde el conocimiento fluye exclusivamente hacia el centro:

```mermaid
graph TD
    subgraph Infrastructure ["Infraestructura (Adaptadores)"]
        Router[Chi Router]
        AuthHandler[Auth HTTP Handler]
        PGRepo[PostgreSQL Adapter]
        RedisRepo[Redis Adapter]
        JWTImpl[JWT Service Adapter]
    end

    subgraph Application ["Aplicación (Casos de Uso)"]
        LoginUC[Login Use Case]
        RefreshUC[Refresh Token Use Case]
    end

    subgraph Domain ["Dominio (Núcleo Puro)"]
        TokenServiceI[Token Service Port]
        UserRepoI[User Repository Port]
        UserEntity[User Entity]
        Errors[Domain Exceptions]
    end

    AuthHandler --> LoginUC
    AuthHandler --> RefreshUC
    Router --> AuthHandler

    LoginUC --> UserRepoI
    LoginUC --> TokenServiceI
    RefreshUC --> TokenServiceI

    PGRepo -- implementa --> UserRepoI
    JWTImpl -- implementa --> TokenServiceI
```

### Principios Aplicados:

1.  **Independencia de Frameworks:** El núcleo no sabe que se usa Chi o pgx.
2.  **Testabilidad:** Se puede testear la lógica de login sin base de datos ni tokens reales usando Mocks.
3.  **Independencia de la UI:** Se podría cambiar HTTP por gRPC simplemente añadiendo un nuevo adaptador.
4.  **Validación en el Tipo:** Uso de **Value Objects** para Email y Password para garantizar que nunca existan datos inválidos en el flujo.

---

## Cambio de Paradigma: Seguridad en el Dominio

En esta versión mejorada, la seguridad no es un detalle técnico sino una regla de negocio:
- **Hasing:** Se abstrae en el dominio.
- **Verificación:** Es responsabilidad de la entidad `User`.
- **Errores:** El dominio lanza excepciones semánticas (ej. `ErrInvalidCredentials`), no errores técnicos de SQL.

---

## Flujos de Datos

### 1. Inicio de Sesión (Login)
1. Periferia HTTP recibe JSON -> DTO.
2. Caso de Uso pide al Repositorio el Usuario por Email.
3. El Usuario (Entidad) verifica su propia contraseña.
4. Si es válido, el Caso de Uso pide al `TokenService` generar los tokens.
5. El Repositorio de Tokens (Redis) persiste la sesión.

### 2. Renovación (Refresh)
1. Periferia HTTP lee Cookie `refresh_token`.
2. Caso de Uso valida el token mediante el puerto `TokenService`.
3. Se rotan los tokens (se invalidan los viejos y se generan nuevos).
4. Se devuelve el nuevo Access Token al cliente.

---

## Base de Datos (Esquema simplificado)

- **Usuarios:** `id (uuid), correo (unique), hash_contrasena, esta_activo (bool), creado_en`.
- **Redis:** `refresh_token:user_id` con TTL dinámico.
