<div align="center">
  <img src="https://raw.githubusercontent.com/golang-samples/gopher-vector/master/gopher.svg" height="120" alt="Go Logo" />
  <br>
  <p><em>Construido con simplicidad, concurrencia y eficiencia en mente.</em></p>
</div>

---

# Auth Module API (Hexagonal + DDD + Clean Architecture)

Este proyecto es una implementación de un microservicio de autenticación siguiendo los principios de **Arquitectura Hexagonal**, **Domain-Driven Design (DDD)** y **Arquitectura Limpia**. El objetivo es garantizar un código altamente testable, desacoplado de la infraestructura y fácil de mantener.

---

## Estructura de Carpetas

A continuación se explica la organización del proyecto basada en capas de cebolla:

```text
auth-api/
├── cmd/
│   └── api/
│       └── main.go          # Punto de entrada y composición de dependencias (DI)
├── internal/
│   ├── auth/                # Módulo central de Autenticación
│   │   ├── domain/          # Capa de Dominio (Núcleo)
│   │   │   ├── entity/      # Entidades de negocio (User)
│   │   │   ├── exception/   # Errores y excepciones de negocio
│   │   │   ├── repository/  # Interfaces (Ports) de persistencia
│   │   │   ├── service/     # Interfaces de servicios de dominio (TokenService)
│   │   │   └── valueobject/ # Objetos de valor (Email, Password)
│   │   ├── application/     # Capa de Aplicación (Casos de Uso)
│   │   │   ├── dto/         # Objetos de transferencia de datos
│   │   │   └── usecase/     # Orquestadores de lógica (Login, Refresh)
│   │   └── infrastructure/  # Capa de Infraestructura (Adapters)
│   │       ├── http/        # Controladores y rutas HTTP
│   │       ├── persistence/ # Implementaciones de Repositorios (Postgres, Redis)
│   │       └── security/    # Seguridad técnica (JWT, Crypto)
│   └── shared/              # Código compartido entre módulos (Config, Utils)
├── docs/                    # Documentación autogenerada (Swagger)
├── go.mod
└── .env                     # Configuración de variables de entorno
```

### Explicación de las Capas:

1.  **Dominio (Domain):** Contiene la lógica pura de negocio. No depende de ninguna librería externa (salvo utilidades de lenguaje). Aquí se definen las interfaces (**Ports**) que la infraestructura debe implementar.
2.  **Aplicación (Application):** Orquesta los casos de uso. Recibe comandos, consulta al dominio y utiliza los repositorios para persistir cambios. No conoce detalles de HTTP ni de bases de datos específicas.
3.  **Infraestructura (Infrastructure):** Contiene los adaptadores (**Adapters**). Aquí reside el servidor HTTP, el router, la lógica de acceso a datos (Queries SQL) y servicios externos (emisión de JWT).
4.  **CMD:** Es la capa de "arranque". Aquí se instancian los objetos de infraestructura, se inyectan en los casos de uso y se levanta el servidor.

---

## Tecnologías

- **Lenguaje:** Go 1.24+
- **HTTP Router:** Chi (Ligero y compatible con `net/http`)
- **Base de Datos:** PostgreSQL con `pgx` (Pool de conexiones eficiente)
- **Caché/Sesiones:** Redis para almacenamiento de Refresh Tokens
- **Seguridad:** JWT (JSON Web Tokens) y Bcrypt (Hashing de contraseñas)
- **Documentación:** Swagger (Swaggo)

---

## Instalación y Uso

1.  **Clonar y Configurar**
    ```bash
    git clone https://github.com/tu-usuario/auth-module-go.git
    cd auth-module-go/auth-api
    cp .env.example .env # Configura tus variables locales
    ```

2.  **Ejecutar con Docker (Recomendado)**
    ```bash
    docker-compose up --build
    ```

3.  **Ejecutar Localmente**
    ```bash
    go mod download
    go run cmd/api/main.go
    ```

---

## Arquitectura de Seguridad (DDD)

A diferencia de arquitecturas tradicionales, la validación de contraseñas se realiza dentro de la **Entidad User** (`user.CheckPassword()`), asegurando que la lógica de seguridad permanezca en el núcleo del sistema y no se disperse en capas de persistencia.

Los errores son **excepciones de dominio** tipadas, lo que permite al adaptador HTTP mapear errores de negocio a códigos de estado HTTP precisos (401, 403, 404, 500) de forma centralizada.

---

## Documentación API

Una vez iniciada la aplicación, puedes acceder a la interfaz de Swagger en:
[http://localhost:8081/swagger/index.html](http://localhost:8081/swagger/index.html)

---

## Autores
* **Skaotico** - *Arquitectura y Desarrollo*
