-- ============================================================
-- ESQUEMA: Gestión de Usuarios
-- Base de datos modular y escalable
-- ============================================================

-- ============================================================
-- TABLA: usuarios
-- Contiene información de autenticación y estado del usuario
-- ============================================================
CREATE TABLE usuarios (
    id BIGSERIAL PRIMARY KEY,
    correo VARCHAR(150) UNIQUE NOT NULL,
    hash_contrasena TEXT NOT NULL,
    esta_activo BOOLEAN DEFAULT TRUE,
    fecha_creacion TIMESTAMPTZ DEFAULT now()
);

COMMENT ON TABLE usuarios IS 'Tabla principal de usuarios del sistema. Contiene credenciales y estado del usuario.';

COMMENT ON COLUMN usuarios.id IS 'Identificador único del usuario';
COMMENT ON COLUMN usuarios.correo IS 'Correo electrónico del usuario (único)';
COMMENT ON COLUMN usuarios.hash_contrasena IS 'Hash de la contraseña del usuario';
COMMENT ON COLUMN usuarios.esta_activo IS 'Indica si el usuario está activo en el sistema';
COMMENT ON COLUMN usuarios.fecha_creacion IS 'Fecha y hora de creación del usuario';

-- ============================================================
-- TABLA: perfiles_usuario
-- Información personal del usuario (relación 1 a 1)
-- ============================================================
CREATE TABLE perfiles_usuario (
    id BIGSERIAL PRIMARY KEY,
    usuario_id BIGINT NOT NULL UNIQUE,
    nombres VARCHAR(100) NOT NULL,
    apellidos VARCHAR(100) NOT NULL,
    fecha_nacimiento DATE,
    telefono VARCHAR(20),
    numero_documento VARCHAR(30),
    fecha_creacion TIMESTAMPTZ DEFAULT now(),

    CONSTRAINT fk_perfiles_usuario_usuario
        FOREIGN KEY (usuario_id)
        REFERENCES usuarios(id)
        ON DELETE CASCADE
);

COMMENT ON TABLE perfiles_usuario IS 'Perfil personal del usuario. Relación uno a uno con usuarios.';

COMMENT ON COLUMN perfiles_usuario.id IS 'Identificador único del perfil';
COMMENT ON COLUMN perfiles_usuario.usuario_id IS 'Referencia al usuario asociado';
COMMENT ON COLUMN perfiles_usuario.nombres IS 'Nombres del usuario';
COMMENT ON COLUMN perfiles_usuario.apellidos IS 'Apellidos del usuario';
COMMENT ON COLUMN perfiles_usuario.fecha_nacimiento IS 'Fecha de nacimiento del usuario';
COMMENT ON COLUMN perfiles_usuario.telefono IS 'Número de teléfono del usuario';
COMMENT ON COLUMN perfiles_usuario.numero_documento IS 'Número de documento de identificación';
COMMENT ON COLUMN perfiles_usuario.fecha_creacion IS 'Fecha de creación del perfil';

-- ============================================================
-- TABLA: direcciones
-- Direcciones del usuario (relación 1 a N)
-- ============================================================
CREATE TABLE direcciones (
    id BIGSERIAL PRIMARY KEY,
    usuario_id BIGINT NOT NULL,
    calle VARCHAR(150) NOT NULL,
    numero VARCHAR(20),
    departamento VARCHAR(20),
    ciudad VARCHAR(100),
    region VARCHAR(100),
    pais VARCHAR(100),
    codigo_postal VARCHAR(20),
    es_principal BOOLEAN DEFAULT FALSE,
    fecha_creacion TIMESTAMPTZ DEFAULT now(),

    CONSTRAINT fk_direcciones_usuario
        FOREIGN KEY (usuario_id)
        REFERENCES usuarios(id)
        ON DELETE CASCADE
);

COMMENT ON TABLE direcciones IS 'Direcciones asociadas a un usuario. Un usuario puede tener múltiples direcciones.';

COMMENT ON COLUMN direcciones.id IS 'Identificador único de la dirección';
COMMENT ON COLUMN direcciones.usuario_id IS 'Referencia al usuario propietario de la dirección';
COMMENT ON COLUMN direcciones.calle IS 'Nombre de la calle';
COMMENT ON COLUMN direcciones.numero IS 'Número de la dirección';
COMMENT ON COLUMN direcciones.departamento IS 'Departamento o unidad';
COMMENT ON COLUMN direcciones.ciudad IS 'Ciudad';
COMMENT ON COLUMN direcciones.region IS 'Región o estado';
COMMENT ON COLUMN direcciones.pais IS 'País';
COMMENT ON COLUMN direcciones.codigo_postal IS 'Código postal';
COMMENT ON COLUMN direcciones.es_principal IS 'Indica si es la dirección principal del usuario';
COMMENT ON COLUMN direcciones.fecha_creacion IS 'Fecha de creación de la dirección';

-- ============================================================
-- ÍNDICES RECOMENDADOS
-- ============================================================
CREATE INDEX idx_usuarios_correo ON usuarios(correo);
CREATE INDEX idx_direcciones_usuario_id ON direcciones(usuario_id);
CREATE INDEX idx_perfiles_usuario_usuario_id ON perfiles_usuario(usuario_id);

-- ============================================================
-- FIN DEL SCRIPT
-- ============================================================
