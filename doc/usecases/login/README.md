# Caso de Uso: Login

## Descripción
Este caso de uso permite a un usuario registrado autenticarse en el sistema utilizando su correo electrónico y contraseña para obtener tokens de acceso (JWT).

## Actores
- **Usuario Registrado**: Persona que desea acceder a las funcionalidades protegidas de la API.

## Precondiciones
- El usuario debe estar registrado previamente en la base de datos.
- Las credenciales deben ser correctas.

## Flujo Principal
1. El usuario envía su correo electrónico y contraseña.
2. El sistema valida la existencia del usuario y la veracidad de la contraseña.
3. El sistema genera un Token de Acceso (Access Token).
4. El sistema genera un Token de Refresco (Refresh Token).
5. El sistema retorna ambos tokens al usuario.

## Ejemplos de Datos

### Entrada (Request Body)
```json
{
  "email": "admin@test.com",
  "password": "mi_password_seguro"
}
```

### Salida (Response Body)
```json
{
  "success": true,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "def456..."
  },
  "timestamp": "2026-02-16T12:45:36Z",
  "path": "/auth/login"
}
```

## Diagramas UML

### Diagrama de Arquitectura
Este diagrama muestra la interacción entre las capas de la arquitectura limpia (Hexagonal/Onion) para este flujo.

```mermaid
graph TD
    subgraph "Capas de Infraestructura"
        H[Login Handler]
        JS[JWT Service]
        RP[Postgres Repository]
    end
    subgraph "Capa de Aplicación"
        UC[Login UseCase]
        DT[Login DTOs]
    end
    subgraph "Capa de Dominio"
        RI[UserRepository Interface]
    end

    H --> UC
    UC --> DT
    UC --> RI
    RI -.->|Implementa| RP
    UC --> JS
```

### Diagrama de Caso de Uso
```mermaid
useCaseDiagram
    Actor User as "Usuario Registrado"
    package "Auth Module" {
        usecase Login as "Iniciar Sesión"
    }
    User --> Login
```

### Diagrama de Secuencia
```mermaid
sequenceDiagram
    autonumber
    actor User as Usuario
    participant API as Auth API
    participant UC as LoginUseCase
    participant Repo as UserRepository
    participant JWT as JWTService

    User->>API: POST /auth/login (email, password)
    API->>UC: Execute(LoginRequest)
    UC->>Repo: FindByEmailAndPassword(ctx, email, password)
    Repo-->>UC: User Entity / error
    
    alt Usuario no encontrado o contraseña incorrecta
        UC-->>API: Error ("credenciales inválidas")
        API-->>User: 401 Unauthorized
    else Usuario válido
        UC->>JWT: GenerateToken(userID)
        JWT-->>UC: AccessToken
        UC->>JWT: GenerateRefreshToken(userID)
        JWT-->>UC: RefreshToken
        UC-->>API: LoginResponse (Token, RefreshToken)
        API-->>User: 200 OK (Tokens)
    end
```

## Postcondiciones
- El usuario recibe tokens válidos para interactuar con la API.
- (Opcional si se implementa) La sesión queda registrada en el sistema.
