FROM golang:1.24-alpine
# Instalamos dependencias esenciales:
# - bash: Necesario para muchos scripts de VS Code Features
# - build-base: Para librerías que usan CGO (C-Go)
# - gcompat: Vital en Alpine para ejecutar binarios compilados para glibc (como el debugger dlv)
RUN apk add --no-cache \
    bash \
    git \
    ca-certificates \
    tzdata \
    build-base \
    gcompat

WORKDIR /workspace

# Copiamos los archivos (aunque el devcontainer hará un mount encima, 
# esto es bueno para que el contenedor tenga estructura base)
COPY . .

# Mantenemos el contenedor vivo
CMD ["sleep", "infinity"]