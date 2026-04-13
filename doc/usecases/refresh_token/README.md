# Caso de Uso: Refresh Token

## Descripción
Este caso de uso permite a un usuario obtener un nuevo Token de Acceso sin necesidad de re-introducir sus credenciales, utilizando un Token de Refresco válido. El sistema aplica "Token Rotation" generando también un nuevo Token de Refresco.

## Actores
- **Usuario Autenticado**: Usuario que posee un Refresh Token válido.

## Precondiciones
- El usuario debe tener un Refresh Token que no haya expirado ni haya sido revocado.

## Flujo Principal
1. El usuario envía el Refresh Token actual.
2. El sistema valida la firma y la expiración del Refresh Token.
3. El sistema extrae el ID de usuario del token.
4. El sistema genera un nuevo Token de Acceso.
5. El sistema genera un nuevo Token de Refresco (Rotación).
6. El sistema retorna ambos tokens nuevos al usuario.

## Ejemplos de Datos

### Entrada (Request Body)
```json
{
  "refresh_token": "def456..."
}
```

### Salida (Response Body)
```json
{
  "success": true,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "ghi789..."
  },
  "timestamp": "2026-02-16T12:45:36Z",
  "path": "/auth/refresh"
}
```

## Diagramas UML

### Diagrama de Arquitectura
Este diagrama muestra cómo el flujo de refresco de token interactúa con los componentes de seguridad y aplicación.

```mermaid
graph TD
    subgraph "Capas de Infraestructura"
        H[Refresh Handler]
        JS[JWT Service]
    end
    subgraph "Capa de Aplicación"
        UC[RefreshToken UseCase]
        DT[Refresh Token DTOs]
    end

    H --> UC
    UC --> DT
    UC --> JS
```

### Diagrama de Caso de Uso
```mermaid
useCaseDiagram
    Actor User as "Usuario Autenticado"
    package "Auth Module" {
        usecase Refresh as "Refrescar Token"
    }
    User --> Refresh
```

### Diagrama de Secuencia
```mermaid
sequenceDiagram
    autonumber
    actor User as Usuario
    participant API as Auth API
    participant UC as RefreshTokenUseCase
    participant JWT as JWTService

    User->>API: POST /auth/refresh (refreshToken)
    API->>UC: Execute(RefreshTokenRequest)
    UC->>JWT: ValidateToken(refreshToken)
    JWT-->>UC: userID / error
    
    alt Token inválido o expirado
        UC-->>API: Error ("refresh token inválido o expirado")
        API-->>User: 401 Unauthorized
    else Token válido
        UC->>JWT: GenerateToken(userID)
        JWT-->>UC: NewAccessToken
        UC->>JWT: GenerateRefreshToken(userID)
        JWT-->>UC: NewRefreshToken
        UC-->>API: LoginResponse (NewToken, NewRefreshToken)
        API-->>User: 200 OK (Tokens)
    end
```

## Postcondiciones
- El usuario obtiene nuevos tokens válidos.
- El Refresh Token anterior deja de ser válido (si se implementa persistencia/lista negra).
