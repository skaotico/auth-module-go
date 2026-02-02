
<div align="center">
  <img src="https://raw.githubusercontent.com/creativetimofficial/public-assets/master/logos/go-logo.png" height="120" alt="Go Logo" />
  <br>
  <p><em>Construido con simplicidad, concurrencia y eficiencia en mente.</em></p>
</div>

---

# Auth Module API

Este proyecto implementa un módulo de autenticación y autorización robusto, diseñado para gestionar identidades de usuarios, validar credenciales y emitir tokens de acceso seguros. Su propósito es servir como una capa centralizada de seguridad para sistemas distribuidos, resolviendo la necesidad de un control de acceso unificado y escalable.

---

## Comenzando

Estas instrucciones te permitirán obtener una copia del proyecto en funcionamiento en tu máquina local para propósitos de desarrollo y pruebas. Consulta la sección **Despliegue** para conocer cómo desplegar el proyecto en un entorno de producción.

---

## Pre-requisitos

Para ejecutar este sistema, necesitarás el siguiente software instalado en tu entorno:

- **Go**: Versión 1.21 o superior.
- **Gestor de dependencias**: Go Modules (integrado en Go).
- **Docker** (Opcional): Para ejecutar contenedores de bases de datos o servicios auxiliares.
- **Base de Datos**: PostgreSQL 14+ (o compatible).

Ejemplo de verificación de instalación de Go:

```bash
go version
# Salida esperada: go version go1.21.0 windows/amd64
```

---

## Instalación

Sigue estos pasos para configurar tu entorno de desarrollo:

1.  **Clonar el repositorio**

    Obtén el código fuente desde el repositorio remoto.

    ```bash
    git clone https://github.com/tu-usuario/auth-module-go.git
    cd auth-module-go
    ```

2.  **Instalar dependencias**

    Descarga las librerías necesarias definidas en el archivo `go.mod`.

    ```bash
    go mod download
    ```

3.  **Configuración de variables de entorno**

    Crea un archivo `.env` en la raíz del proyecto (basado en `.env.example` si existe) y configura las credenciales de base de datos y puertos.

    ```bash
    cp .env.example .env
    # Edita el archivo .env con tus configuraciones locales
    ```

4.  **Ejecutar la aplicación**

    Inicia el servidor en modo de desarrollo.

    ```bash
    go run cmd/api/main.go
    ```

    Deberías ver una salida indicando que el servidor está escuchando en el puerto configurado (ej. :8080).

---

## Ejecutando las pruebas

Para garantizar la integridad del sistema, se dispone de un conjunto de pruebas automatizadas.

Para ejecutar todas las pruebas unitarias y de integración:

```bash
go test ./... -v
```

Esto recorrerá todos los paquetes del proyecto, ejecutando los archivos `_test.go` y mostrando una salida detallada (`-v`).

---

## Análisis de pruebas end-to-end

Las pruebas End-to-End (E2E) validan el flujo completo de autenticación, desde la solicitud HTTP hasta la persistencia en base de datos y la respuesta al cliente.

Estas pruebas aseguran que:
- Los endpoints públicos y privados responden correctamente.
- La generación y validación de tokens JWT funciona según lo esperado.
- La integración con la base de datos es correcta.

Ejemplo de ejecución (requiere el entorno levantado):

```bash
# Ejemplo genérico, ajustar según herramienta de E2E usada
go test ./tests/e2e/...
```

---

## Pruebas de estilo de código

El proyecto sigue estrictamente las convenciones de estilo de Go (`gofmt`) y utiliza linters para garantizar la calidad y mantenibilidad del código estático.

Se verifica:
- Formato estándar de Go.
- Detección de errores potenciales y complejidad ciclomática.
- Nombres de variables y comentarios exportados.

Ejemplo de verificación con `golangci-lint`:

```bash
golangci-lint run
```

---

## Despliegue

Para desplegar este sistema en un entorno productivo, considera lo siguiente:

- **Variables de Entorno**: Asegurate de inyectar las variables sensibles (DB_PASSWORD, JWT_SECRET, etc.) a través del orquestador o sistema de gestión de secretos.
- **Docker**: Se recomienda construir una imagen Docker optimizada (multi-stage build) para minimizar el tamaño y superficie de ataque.
- **Seguridad**: Configura TLS/SSL y asegura que el puerto de base de datos no esté expuesto públicamente.

---

## Generar / Compilar Swagger 🔧

La API incluye documentación Swagger que puede generarse y actualizarse con la herramienta `swag` (swaggo/swag).

Pasos básicos:

1. Instalar la herramienta `swag` (si no la tienes):

```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

2. Generar la documentación desde la raíz del proyecto:

```bash
swag init -g cmd/api/main.go -o docs
```

Esto actualizará/creará archivos dentro de `docs/` (por ejemplo `docs/docs.go`, `docs/swagger.json`, `docs/swagger.yaml`).

3. Ver la UI de Swagger:

- Arranca la aplicación:

```bash
go run cmd/api/main.go
```

- Abre en tu navegador:

```
http://localhost:8080/swagger/index.html
```

(Ajusta el puerto si tu configuración usa otro valor.)

Notas:

- Mantén las anotaciones Swagger (`@Summary`, `@Param`, `@Success`, etc.) en tus handlers para que `swag` las incluya en la documentación.
- Después de regenerar la documentación, recompila el proyecto si lo deseas:

```bash
go build ./...
```

---

## Construido con

El proyecto se sustenta en tecnologías modernas y eficientes:

- **Go**: Lenguaje principal de desarrollo.
-  **Chi** / **Standard Lib**: Enrutamiento y manejo HTTP (ajustar según implementación real).
- **PostgreSQL**: Motor de base de datos relacional.
- **JWT-Go**: Gestión de JSON Web Tokens.
- **Viper** (Opcional): Gestión de configuración.

---

## Contribuyendo

¡Las contribuciones son bienvenidas! Por favor, lee el archivo `CONTRIBUTING.md` para detalles sobre nuestro código de conducta, y el proceso para enviarnos pull requests.

---

## Wiki

Puedes encontrar más información detallada sobre la arquitectura, guías de uso de la API y políticas de seguridad en la [Wiki del proyecto](https://github.com/tu-usuario/auth-module-go/wiki).

---

## Versionado

Usamos [SemVer](http://semver.org/) para el versionado. Para todas las versiones disponibles, mira los [tags en este repositorio](https://github.com/tu-usuario/auth-module-go/tags).

---

## Autores

* **Desarrollador Principal** - *Trabajo Inicial & Arquitectura* - [Skaotico](https://github.com/skaotico)

También puedes ver la lista completa de [contribuyentes](https://github.com/tu-usuario/auth-module-go/contributors) que han participado en este proyecto.

---

## Licencia

<!-- Este proyecto está bajo la Licencia MIT - mira el archivo [LICENSE.md](LICENSE.md) para detalles. -->

---

## Agradecimientos

* A la comunidad de Go por su excelente documentación y herramientas.
* A todo el equipo de desarrollo por su constante esfuerzo.
* ☕ Si este proyecto te ha sido útil, considera invitarme un café.
* **Donaciones opcionales**:
  `0xf253fc233333078436d111175e5a76a649890000`
