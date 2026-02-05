# Despliegue con Docker - Auth API

Esta documentación detalla cómo construir, configurar y ejecutar el contenedor de Docker para el módulo de Auth API.

## Pre-requisitos

- Docker instalado y en funcionamiento.
- Archivo `.env` configurado en la raíz de `auth-api/` (opcional si se pasan las variables manualmente).

## Construcción de la Imagen

Desde el directorio `auth-api/`, ejecuta el siguiente comando para construir la imagen:

```bash
docker build -t auth-api:latest .
```

### Detalles del Dockerfile
El [Dockerfile](../../../auth-api/Dockerfile) utiliza una estrategia de **multi-stage build**:
1.  **Stage 1 (Build)**: Utiliza `golang:1.24-alpine` para compilar el binario de forma estática, optimizando el tamaño con flags `-s -w`.
2.  **Stage 2 (Runtime)**: Utiliza `alpine:latest` como base ligera, incluyendo solo el binario y dependencias mínimas como certificados CA y datos de zona horaria.

## Configuración

El contenedor se configura principalmente a través de variables de entorno. Puedes usar el archivo `.env` existente o pasar las variables al comando `docker run`.

### Variables Principales
- `PORT`: Puerto donde escuchará la API (por defecto `8080`).
- `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`: Configuración de PostgreSQL.
- `JWT_SECRET`: Clave secreta para la firma de tokens.

## Ejecución

### Modo Estándar
Para levantar el contenedor mapeando el puerto 8080:

```bash
docker run -d \
  --name auth-api-service \
  -p 8080:8080 \
  --env-file .env \
  auth-api:latest
```

### Verificación
Puedes verificar que el servicio está arriba consultando el health check (si está implementado) o la documentación de Swagger:

```bash
curl http://localhost:8080/swagger/index.html
```

## Recomendaciones para Producción

1.  **Logs**: Redirige los logs del contenedor a un sistema centralizado (CloudWatch, ELK, etc.).
2.  **Seguridad**: No incluyas el archivo `.env` dentro de la imagen (está ignorado por `.dockerignore`). Usa secretos de orquestadores (Kubernetes Secrets, Docker Secrets).
3.  **Recursos**: Limita el uso de CPU y Memoria al ejecutar el contenedor:
    ```bash
    docker run -d --cpus="0.5" --memory="512m" ... auth-api:latest
    ```
