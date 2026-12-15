-- ============================================================================
-- ESQUEMA DE BASE DE DATOS: RUSTDESK PANEL (UEI SISTEMAS)
-- Motor: PostgreSQL
-- Uso: psql -U <usuario> -d <base_datos> -f public/base_datos/schema.sql
-- ============================================================================

CREATE TABLE IF NOT EXISTS rustdesk_nodes (
    id VARCHAR(50) PRIMARY KEY,
    hostname VARCHAR(150) NOT NULL,
    ip_address VARCHAR(50),
    status VARCHAR(50) DEFAULT 'Activo',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS rustdesk_users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(80) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    nombre_completo VARCHAR(150) NOT NULL,
    activo BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Usuario inicial de ejemplo (clave SHA-256; cámbiala o agrégala según tu entorno):
-- INSERT INTO rustdesk_users (username, password_hash, nombre_completo, activo)
-- VALUES ('avega', '<hash_sha256_en_minusculas>', 'Ing. Anhgelo Vega', TRUE)
-- ON CONFLICT (username) DO NOTHING;